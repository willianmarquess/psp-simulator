[CmdletBinding()]
param(
    [int[]]$CreateRates = @(100, 250, 500, 1000, 1500),
    [int[]]$LifecycleRates = @(10, 25, 50, 100, 200),
    [ValidateRange(5,600)][int]$Seconds = 30,
    [ValidateRange(5,60)][int]$WarmupSeconds = 10,
    [ValidateRange(1,1024)][int]$MaxVUs = 512,
    [double]$MaxRequestP99Ms = 500,
    [double]$MaxFlowP99Ms = 1500,
    [double]$MaxCallbackP99Ms = 5000,
    [string]$ProjectName = ('psp-perf-' + [DateTimeOffset]::UtcNow.ToString('yyyyMMddHHmmss')),
    [string]$OutputDirectory,
    [switch]$KeepRunning
)

Set-StrictMode -Version Latest
$ErrorActionPreference = 'Stop'
$repo = Split-Path $PSScriptRoot -Parent
if (-not $OutputDirectory) { $OutputDirectory = Join-Path $repo ".artifacts/performance/$ProjectName" }
$OutputDirectory = [IO.Path]::GetFullPath($OutputDirectory)
[IO.Directory]::CreateDirectory($OutputDirectory) | Out-Null
$compose = Join-Path $repo 'compose.performance.yaml'
$env:PSP_PERF_OUTPUT = $OutputDirectory.Replace('\','/')
$monitor = $null
$ownsStack = $false
$rows = [Collections.Generic.List[object]]::new()
$stopFile = Join-Path $OutputDirectory 'monitor.stop'
$phaseFile = Join-Path $OutputDirectory 'phase.txt'
if (Test-Path $stopFile) { throw 'Diretório de saída já usado; escolha outro para preservar os resultados anteriores.' }
foreach ($rate in @($CreateRates) + @($LifecycleRates)) { if ($rate -le 0) { throw 'Taxas precisam ser positivas.' } }

function Docker-Text {
    param([string[]]$Arguments)
    $output = & docker @Arguments
    if ($LASTEXITCODE -ne 0) { throw "Docker falhou: $($Arguments -join ' ')" }
    return ($output -join "`n")
}
function Compose-Text {
    param([string[]]$Arguments)
    return Docker-Text -Arguments (@('compose','-f',$compose,'-p',$ProjectName) + $Arguments)
}
function Write-JsonFile {
    param([string]$Name,[object]$Value)
    [IO.File]::WriteAllText((Join-Path $OutputDirectory $Name),($Value | ConvertTo-Json -Depth 30))
}
function Pg-Json {
    param([string]$Sql)
    $text = Compose-Text -Arguments @('exec','-T','postgres','psql','-X','-A','-t','-U','postgres','-d','psp_performance','-c',$Sql)
    return $text | ConvertFrom-Json -AsHashtable
}
$snapshotSql = @'
SELECT json_build_object(
 'db',(SELECT row_to_json(d) FROM (SELECT xact_commit,xact_rollback,blks_read,blks_hit,blk_read_time,blk_write_time,temp_bytes,deadlocks FROM pg_stat_database WHERE datname=current_database()) d),
 'wal',(SELECT row_to_json(w) FROM (SELECT wal_bytes,wal_records,wal_write,wal_sync,wal_write_time,wal_sync_time,wal_buffers_full FROM pg_stat_wal) w),
 'jobs',(SELECT json_build_object('pending',count(*) FILTER (WHERE status='PENDING'),'failed',count(*) FILTER (WHERE status='FAILED')) FROM simulator_job),
 'rows',(SELECT json_build_object('cob',(SELECT count(*) FROM cob),'pix',(SELECT count(*) FROM pix),'refund',(SELECT count(*) FROM refund),'bytes',pg_database_size(current_database()))),
 'queries',(SELECT json_agg(q) FROM (SELECT left(query,200) AS query,calls,total_exec_time,mean_exec_time,shared_blks_hit,shared_blks_read,wal_bytes FROM pg_stat_statements ORDER BY total_exec_time DESC LIMIT 12) q)
);
'@
function Snapshot {
    param([string]$Name)
    $result = Pg-Json -Sql $snapshotSql
    Write-JsonFile -Name "$Name-postgres.json" -Value $result
    return $result
}
function Cgroup {
    param([string]$Service)
    $text = Compose-Text -Arguments @('exec','-T',$Service,'cat','/sys/fs/cgroup/cpu.stat','/sys/fs/cgroup/memory.events','/sys/fs/cgroup/memory.peak')
    $result = @{time=[DateTimeOffset]::UtcNow.ToString('o')}
    foreach ($line in $text.Split("`n")) {
        if ($line -match '^(\w+)\s+(\d+)$') { $result[$Matches[1]]=[long]$Matches[2] }
        elseif ($line -match '^\d+$') { $result.peakBytes=[long]$line }
    }
    return $result
}
function Drain-Webhooks {
    $deadline = [DateTimeOffset]::UtcNow.AddSeconds(60)
    do {
        $jobs = Pg-Json -Sql "SELECT json_build_object('pending',count(*) FILTER(WHERE status='PENDING'),'failed',count(*) FILTER(WHERE status='FAILED')) FROM simulator_job;"
        if ($jobs.pending -eq 0) { return $jobs }
        Start-Sleep -Seconds 1
    } while ([DateTimeOffset]::UtcNow -lt $deadline)
    return $jobs
}
function Metric {
    param([hashtable]$Data,[string]$Name,[string]$Statistic)
    if (-not $Data.metrics.ContainsKey($Name)) { return 0.0 }
    $values = $Data.metrics[$Name].values
    if (-not $values.ContainsKey($Statistic)) { return 0.0 }
    return [double]$values[$Statistic]
}
function Run-Phase {
    param([string]$Mode,[int]$Rate,[int]$Duration,[string]$Name,[switch]$Warmup)
    Write-Host "Iniciando $Name — alvo $Rate transações/s, $Duration s"
    $drained = Drain-Webhooks
    if ($drained.pending -gt 0) { throw 'Fila anterior não drenou em 60s; interrompendo para não misturar as fases.' }
    Compose-Text -Arguments @('exec','-T','sink','/sink','reset','http://127.0.0.1:9000/reset') | Out-Null
    [IO.File]::WriteAllText($phaseFile,$Name)
    $before = Snapshot -Name "$Name-before"
    $cpuApp = Cgroup -Service app
    $cpuDb = Cgroup -Service postgres
    $runId = [DateTimeOffset]::UtcNow.ToUnixTimeMilliseconds().ToString('x').PadLeft(16,'0')
    $arguments = @('compose','-f',$compose,'-p',$ProjectName,'--profile','load','run','--rm','-T','--name',"$ProjectName-k6",'-e',"MODE=$Mode",'-e',"RATE=$Rate",'-e',"SECONDS=$Duration",'-e',"PHASE=$Name",'-e',"RUN_ID=$runId",'-e',"MAX_VUS=$MaxVUs",'-e',"PREALLOCATED_VUS=$([Math]::Min(128,$MaxVUs))",'k6','run','--quiet','/scripts/load.js')
    & docker @arguments *> (Join-Path $OutputDirectory "$Name.log")
    $exitCode = $LASTEXITCODE
    $endApp = Cgroup -Service app
    $endDb = Cgroup -Service postgres
    $after = Snapshot -Name "$Name-after"
    $drainStart = [DateTimeOffset]::UtcNow
    $jobs = Drain-Webhooks
    $drainSeconds = ([DateTimeOffset]::UtcNow-$drainStart).TotalSeconds
    $sinkText = Compose-Text -Arguments @('exec','-T','sink','/sink','get','http://127.0.0.1:9000/stats')
    $sink = $sinkText | ConvertFrom-Json -AsHashtable
    $path = Join-Path $OutputDirectory "$Name.json"
    if (-not (Test-Path $path)) { throw "Fase $Name sem resumo k6. Consulte $Name.log (exit $exitCode)." }
    $raw = Get-Content -LiteralPath $path -Raw | ConvertFrom-Json -AsHashtable
    $elapsed = [double]$raw.state.testRunDurationMs/1000
    $started = Metric $raw transactions_started count
    $completed = Metric $raw transactions_completed count
    $requests = Metric $raw measured_requests count
    $failed = Metric $raw transaction_failed rate
    $p99 = Metric $raw request_latency 'p(99)'
    $flowP99 = Metric $raw transaction_latency 'p(99)'
    $offered = $Rate*$Duration
    $delivered = $started/$offered
    $appCpu = 100*([double]$endApp.usage_usec-[double]$cpuApp.usage_usec)/1e6/(([DateTimeOffset]$endApp.time-[DateTimeOffset]$cpuApp.time).TotalSeconds)
    $dbCpu = 100*([double]$endDb.usage_usec-[double]$cpuDb.usage_usec)/1e6/(([DateTimeOffset]$endDb.time-[DateTimeOffset]$cpuDb.time).TotalSeconds)
    $read = [double]$after.db.blks_read-[double]$before.db.blks_read
    $hit = [double]$after.db.blks_hit-[double]$before.db.blks_hit
    $stable = $exitCode -eq 0 -and $delivered -ge .99 -and $failed -le .001 -and $p99 -le $MaxRequestP99Ms -and ($Mode -eq 'create' -or ($flowP99 -le $MaxFlowP99Ms -and $sink.p99_ms -le $MaxCallbackP99Ms -and $jobs.pending -eq 0 -and $jobs.failed -eq $before.jobs.failed -and $sink.unique_events -ge 2*$completed)) -and $endApp.oom_kill -eq $cpuApp.oom_kill -and $endDb.oom_kill -eq $cpuDb.oom_kill
    $row = [ordered]@{
        Phase=$Name; Mode=$Mode; TargetTPS=$Rate; Seconds=$Duration; RunSeconds=[Math]::Round($elapsed,3)
        Started=$started; Completed=$completed; SuccessfulTPS=[Math]::Round($completed/$elapsed,2); HTTP_RPS=[Math]::Round($requests/$elapsed,2)
        OfferedStartedPct=[Math]::Round(100*$delivered,2); Dropped=(Metric $raw dropped_iterations count); ErrorPct=[Math]::Round(100*$failed,3)
        P10_ms=(Metric $raw request_latency 'p(10)'); P25_ms=(Metric $raw request_latency 'p(25)'); P50_ms=(Metric $raw request_latency 'p(50)'); P75_ms=(Metric $raw request_latency 'p(75)')
        P90_ms=(Metric $raw request_latency 'p(90)'); P95_ms=(Metric $raw request_latency 'p(95)'); P99_ms=$p99; P999_ms=(Metric $raw request_latency 'p(99.9)'); Max_ms=(Metric $raw request_latency max)
        FlowP50_ms=(Metric $raw transaction_latency 'p(50)'); FlowP95_ms=(Metric $raw transaction_latency 'p(95)'); FlowP99_ms=$flowP99
        AppCPU_pct=[Math]::Round($appCpu,2); PostgresCPU_pct=[Math]::Round($dbCpu,2)
        AppThrottled_ms=([double]$endApp.throttled_usec-[double]$cpuApp.throttled_usec)/1000
        AppPeakMiB=[Math]::Round([double]$endApp.peakBytes/1MB,2)
        PostgresCacheHitPct= $(if ($read+$hit -gt 0) {[Math]::Round(100*$hit/($read+$hit),3)} else {100})
        WALSync_ms=([double]$after.wal.wal_sync_time-[double]$before.wal.wal_sync_time)
        Callbacks=$sink.unique_events; CallbackP50_ms=$sink.p50_ms; CallbackP95_ms=$sink.p95_ms; CallbackP99_ms=$sink.p99_ms
        PendingAtEnd=$after.jobs.pending; PendingAfterDrain=$jobs.pending; DrainSeconds=[Math]::Round($drainSeconds,2)
        FailedJobs=([long]$jobs.failed-[long]$before.jobs.failed); AppOOMKills=([long]$endApp.oom_kill-[long]$cpuApp.oom_kill); PostgresOOMKills=([long]$endDb.oom_kill-[long]$cpuDb.oom_kill)
        DatabaseMiB=[Math]::Round([double]$after.rows.bytes/1MB,2); Stable=$stable; K6Exit=$exitCode
    }
    Write-JsonFile -Name "$Name-observations.json" -Value @{summary=$row;callback=$sink;appBefore=$cpuApp;appAfter=$endApp;dbBefore=$cpuDb;dbAfter=$endDb}
    if (-not $Warmup) { $rows.Add([pscustomobject]$row); Write-JsonFile -Name 'results.json' -Value @($rows.ToArray()); $rows | Export-Csv -LiteralPath (Join-Path $OutputDirectory 'results.csv') -NoTypeInformation }
    Write-Host ("Concluído {0}: {1} TPS, P99 {2:N2}ms, erros {3}%, estável={4}" -f $Name,$row.SuccessfulTPS,$p99,$row.ErrorPct,$stable)
    return [pscustomobject]$row
}

Push-Location $repo
try {
    $existing = Compose-Text -Arguments @('ps','-aq')
    if ($existing.Trim()) { throw 'Já existem containers neste projeto de performance. Use outro ProjectName para uma base isolada.' }
    $info = (Docker-Text -Arguments @('info','--format','{{json .}}')) | ConvertFrom-Json
    if ($info.MemTotal -lt 7GB) { throw 'Este perfil requer ao menos 7 GiB na VM Docker.' }
    Write-JsonFile -Name 'environment.json' -Value @{startedUTC=[DateTimeOffset]::UtcNow.ToString('o');project=$ProjectName;dockerCPUs=$info.NCPU;dockerMemoryBytes=$info.MemTotal;os=$info.OperatingSystem;dockerVersion=$info.ServerVersion;app=@{cpus=2;memoryGiB=1;pool=64;logLevel='warn'};postgres=@{cpus=4;memoryGiB=4;sharedBuffersGiB=1;fsync=$true;synchronousCommit=$true};criteria=@{requestP99Ms=$MaxRequestP99Ms;flowP99Ms=$MaxFlowP99Ms;callbackP99Ms=$MaxCallbackP99Ms;maxErrorPct=.1;minOfferedStartedPct=99};createRates=$CreateRates;lifecycleRates=$LifecycleRates;seconds=$Seconds;maxVUs=$MaxVUs}
    $ownsStack = $true
    Compose-Text -Arguments @('up','--build','-d','--wait','app','sink') | Out-Null
    foreach ($service in @('app','postgres','sink')) {
        $id=(Compose-Text -Arguments @('ps','-q',$service)).Trim()
        $inspect=(Docker-Text -Arguments @('inspect',$id)) | ConvertFrom-Json
        Write-JsonFile -Name "$service-container.json" -Value @{id=$id;image=$inspect[0].Image;cpuNano=$inspect[0].HostConfig.NanoCpus;memoryBytes=$inspect[0].HostConfig.Memory;memorySwapBytes=$inspect[0].HostConfig.MemorySwap}
    }
    [IO.File]::WriteAllText($phaseFile,'idle')
    $monitor = Start-Job -ArgumentList $ProjectName,$OutputDirectory,$phaseFile,$stopFile,$compose -ScriptBlock {
        param($project,$directory,$phasePath,$stopPath,$config)
        while (-not (Test-Path $stopPath)) {
            $values=@()
            foreach ($line in (& docker stats --no-stream --format '{{json .}}' 2>$null)) {
                try { $item=$line | ConvertFrom-Json;if ($item.Name.StartsWith($project)) {$values+=$item} } catch { }
            }
            $phase=try { [IO.File]::ReadAllText($phasePath) } catch {'unknown'}
            @{time=[DateTimeOffset]::UtcNow.ToString('o');phase=$phase;containers=$values} | ConvertTo-Json -Depth 8 -Compress | Add-Content -LiteralPath (Join-Path $directory 'resources.jsonl') -Encoding utf8
            $sql="SELECT json_build_object('time',clock_timestamp(),'waits',(SELECT json_agg(w) FROM (SELECT state,wait_event_type,wait_event,count(*) FROM pg_stat_activity WHERE datname=current_database() AND pid<>pg_backend_pid() GROUP BY state,wait_event_type,wait_event) w));"
            $sample=& docker compose -f $config -p $project exec -T postgres psql -X -A -t -U postgres -d psp_performance -c $sql 2>$null
            if ($LASTEXITCODE -eq 0) { @{phase=$phase;sample=($sample -join '') | ConvertFrom-Json} | ConvertTo-Json -Depth 8 -Compress | Add-Content -LiteralPath (Join-Path $directory 'postgres-waits.jsonl') -Encoding utf8 }
            Start-Sleep -Seconds 2
        }
    }
    Run-Phase create 50 $WarmupSeconds warmup-create -Warmup | Out-Null
    foreach ($rate in $CreateRates) { Run-Phase create $rate $Seconds "create-$rate" | Out-Null }
    Run-Phase lifecycle 5 $WarmupSeconds warmup-lifecycle -Warmup | Out-Null
    foreach ($rate in $LifecycleRates) { $phaseResult=Run-Phase lifecycle $rate $Seconds "lifecycle-$rate"; if ($phaseResult.PendingAfterDrain -gt 0) {Write-Host 'Interrompendo aumento: fila de callbacks não drenou em 60s.';break} }
    Write-JsonFile -Name 'run-status.json' -Value @{completed=$true;finishedUTC=[DateTimeOffset]::UtcNow.ToString('o')}
    Write-Host "Resultados: $OutputDirectory"
}
finally {
    [IO.File]::WriteAllText($stopFile,'stop')
    if ($monitor) { Wait-Job $monitor -Timeout 15 | Out-Null; if ($monitor.State -eq 'Running') {Stop-Job $monitor};Receive-Job $monitor | Out-Null;Remove-Job $monitor }
    if ($ownsStack -and -not $KeepRunning) { & docker compose -f $compose -p $ProjectName down | Out-Host }
    Pop-Location
    if ($rows.Count -gt 0) { & (Join-Path $PSScriptRoot 'performance/report.ps1') -Directory $OutputDirectory }
}
