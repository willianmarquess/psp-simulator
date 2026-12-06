param([Parameter(Mandatory)][string]$Directory)
Set-StrictMode -Version Latest
$ErrorActionPreference='Stop'
$rows=@(Get-Content -LiteralPath (Join-Path $Directory 'results.json') -Raw | ConvertFrom-Json)
$environment=Get-Content -LiteralPath (Join-Path $Directory 'environment.json') -Raw | ConvertFrom-Json
$resourcePath=Join-Path $Directory 'resources.jsonl'
$samples=if (Test-Path $resourcePath) {@(Get-Content -LiteralPath $resourcePath | ForEach-Object {try {$_ | ConvertFrom-Json} catch {}})} else {@()}
$complete=Test-Path (Join-Path $Directory 'run-status.json')
function N([double]$Value) {return $Value.ToString('F2',[cultureinfo]::InvariantCulture)}
function MiB([string]$Memory) {
    $value=$Memory.Split('/')[0].Trim()
    if ($value -notmatch '^([\d.]+)([A-Za-z]+)$') {return 0.0}
    $number=[double]::Parse($Matches[1],[cultureinfo]::InvariantCulture)
    switch ($Matches[2]) {'GiB' {return $number*1024};'MiB' {return $number};'KiB' {return $number/1024};'GB' {return $number*1e9/1MB};'MB' {return $number*1e6/1MB};default {return $number/1MB}}
}
$text=[Collections.Generic.List[string]]::new()
$text.Add('# Relatório de performance do PSP Simulator')
$text.Add('')
$startedUTC=([DateTimeOffset]$environment.startedUTC).ToUniversalTime().ToString('o')
$text.Add("Início UTC: $startedUTC. Execução completa: $complete. Dados brutos: results.json, results.csv, arquivos k6 por fase, resources.jsonl e snapshots PostgreSQL.")
$text.Add('')
$text.Add('## Ambiente e critério')
$text.Add('')
$text.Add("PSP: 2 CPUs, 1 GiB, GOMAXPROCS=2, GOMEMLIMIT=850 MiB, pool 64/16 e log warn. PostgreSQL 17: 4 CPUs, 4 GiB, shared_buffers=1 GiB e effective_cache_size=3 GiB; fsync/synchronous_commit ligados. Gerador k6 1.0.0: até 4 CPUs/1,5 GiB, $($environment.maxVUs) VUs máximos. Receptor de callbacks: 1 CPU/128 MiB. VM Docker: $($environment.dockerCPUs) CPUs lógicas e $(N ($environment.dockerMemoryBytes/1GB)) GiB; $($environment.os).")
$text.Add('')
$text.Add("Critério exploratório: pelo menos 99% da carga iniciada, erros de transação <= 0,1%, P99 HTTP <= $($environment.criteria.requestP99Ms) ms; no fluxo completo, P99 do fluxo <= $($environment.criteria.flowP99Ms) ms, P99 callback <= $($environment.criteria.callbackP99Ms) ms, entrega dos eventos, ausência de novos jobs falhos e fila drenada. Não é um SLA de produção.")
$text.Add('')
$text.Add('Criação: uma transação = POST /cob. Fluxo completo: criação, pagamento simulado, consulta Pix, solicitação de devolução, conclusão simulada e consulta da cobrança (seis HTTP), mais dois callbacks reais assíncronos. Sem HTTPS/mTLS, sem leitura de QR/JWS e sem listagens. Outros serviços do host não foram interrompidos.')
$text.Add('')
$text.Add('## Resultados por fase')
$text.Add('')
$text.Add('| Fase | Alvo TPS | TPS completos/s | HTTP req/s | Carga iniciada % | Erros % | P50 HTTP ms | P95 ms | P99 ms | P99,9 ms | Critério |')
$text.Add('|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|')
foreach ($r in $rows) {$text.Add("| $($r.Phase) | $($r.TargetTPS) | $(N $r.SuccessfulTPS) | $(N $r.HTTP_RPS) | $(N $r.OfferedStartedPct) | $(N $r.ErrorPct) | $(N $r.P50_ms) | $(N $r.P95_ms) | $(N $r.P99_ms) | $(N $r.P999_ms) | $($r.Stable) |")}
$text.Add('')
$text.Add('P10/P25/P75/P90, máximo, latência do fluxo completo, latência de requisições bem-sucedidas e métricas por operação estão nos CSV/JSON. TPS usa transações completas e tempo efetivo medido pelo k6, incluindo eventual término de requisições após a janela de emissão. Não confundir HTTP req/s com TPS do fluxo de seis chamadas.')
$text.Add('')
$text.Add('## Recursos e banco')
$text.Add('')
$text.Add('| Fase | CPU PSP média % da cota | CPU PG média % da cota | Pico CPU PSP % da cota | Pico memória PSP MiB | Pico memória PG MiB | Pico CPU gerador % da cota | Cache hit PG % | WAL fsync ms acumulados | Banco MiB |')
$text.Add('|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|')
$resourceRows=@()
foreach ($r in $rows) {
    $containers=@($samples | Where-Object {$_.phase -eq $r.Phase} | ForEach-Object {$_.containers})
    $app=@($containers | Where-Object {$_.Name -match '-app-\d+$'})
    $db=@($containers | Where-Object {$_.Name -match '-postgres-\d+$'})
    $generator=@($containers | Where-Object {$_.Name -match '-k6$'})
    $appPeak=0.0;$appMemory=0.0;$dbMemory=0.0;$generatorPeak=0.0
    foreach ($v in $app) {$appPeak=[Math]::Max($appPeak,[double]::Parse($v.CPUPerc.TrimEnd('%'),[cultureinfo]::InvariantCulture)/2);$appMemory=[Math]::Max($appMemory,(MiB $v.MemUsage))}
    foreach ($v in $db) {$dbMemory=[Math]::Max($dbMemory,(MiB $v.MemUsage))}
    foreach ($v in $generator) {$generatorPeak=[Math]::Max($generatorPeak,[double]::Parse($v.CPUPerc.TrimEnd('%'),[cultureinfo]::InvariantCulture)/4)}
    $resourceRows+=[pscustomobject]@{phase=$r.Phase;appCPUQuotaPct=$r.AppCPU_pct/2;dbCPUQuotaPct=$r.PostgresCPU_pct/4;appPeakCPUQuotaPct=$appPeak;appMemoryPeakMiB=$appMemory;dbMemoryPeakMiB=$dbMemory;generatorPeakCPUQuotaPct=$generatorPeak}
    $text.Add("| $($r.Phase) | $(N ($r.AppCPU_pct/2)) | $(N ($r.PostgresCPU_pct/4)) | $(N $appPeak) | $(N $appMemory) | $(N $dbMemory) | $(N $generatorPeak) | $(N $r.PostgresCacheHitPct) | $(N $r.WALSync_ms) | $(N $r.DatabaseMiB) |")
}
$resourceRows | ConvertTo-Json -Depth 5 | Set-Content -LiteralPath (Join-Path $Directory 'resource-summary.json') -Encoding utf8
$text.Add('')
$text.Add('CPU média deriva dos contadores cgroup entre snapshots da fase e inclui inicialização/finalização do gerador. Picos e memória são amostras docker stats, aproximadamente a cada 3–5s; não são máximos contínuos. CPU normalizada por cota: 100% PSP = 2 CPUs, 100% PG = 4 CPUs. Memória Docker desconta cache de arquivos; memory.peak bruto de cada container está nos JSON. Banco com CPU ociosa ainda pode sofrer espera por WAL/I/O/locks: consultar postgres-waits.jsonl e pg_stat_statements dos snapshots antes de concluir o limitador.')
$text.Add('')
$text.Add('## Fluxo e callbacks')
$text.Add('')
$text.Add('| Fase | P50 fluxo ms | P95 fluxo ms | P99 fluxo ms | Eventos aceitos | P50 callback ms | P95 callback ms | P99 callback ms | Fila ao fim | Fila após dreno | Dreno s | Jobs falhos |')
$text.Add('|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|')
foreach ($r in $rows | Where-Object {$_.Mode -eq 'lifecycle'}) {$text.Add("| $($r.Phase) | $(N $r.FlowP50_ms) | $(N $r.FlowP95_ms) | $(N $r.FlowP99_ms) | $($r.Callbacks) | $(N $r.CallbackP50_ms) | $(N $r.CallbackP95_ms) | $(N $r.CallbackP99_ms) | $($r.PendingAtEnd) | $($r.PendingAfterDrain) | $(N $r.DrainSeconds) | $($r.FailedJobs) |")}
$text.Add('')
$text.Add('Callback: intervalo entre horário de pagamento/liquidação da devolução no payload e aceitação pelo receptor. Percentis do receptor usam amostras ordenadas e não a interpolação de quantis do k6. Esperam-se dois eventos por fluxo completo; se restarem pendências, os percentis cobrem apenas os eventos já aceitos e subestimam a espera dos restantes. A drenagem tem limite de 60s e não conta como TPS da fase. Uma fila que só termina depois da emissão indica que a API aceitou trabalho mais rapidamente que o processamento assíncrono.')
$text.Add('')
$text.Add('## Faixa validada')
$text.Add('')
foreach ($mode in @('create','lifecycle')) {
    $good=@($rows | Where-Object {$_.Mode -eq $mode -and $_.Stable} | Sort-Object TargetTPS)
    $bad=@($rows | Where-Object {$_.Mode -eq $mode -and -not $_.Stable} | Sort-Object TargetTPS)
    if ($good.Count) {$best=$good[-1];$text.Add("- ${mode}: maior alvo aprovado $($best.TargetTPS) TPS, com $(N $best.SuccessfulTPS) TPS completos/s observados.")} else {$text.Add("- ${mode}: nenhum alvo atendeu todos os critérios exploratórios.")}
    if ($bad.Count) {$text.Add("- ${mode}: primeiro alvo que não atendeu ao critério: $($bad[0].TargetTPS) TPS.")}
}
$text.Add('')
$text.Add('Esta é a maior faixa validada nesta amostra, não uma garantia de capacidade sustentada. São etapas curtas, carga crescente e banco acumulando dados; os percentis P99,9 têm menos observações nas fases pequenas. Não houve teste de longa duração, failover ou carga distribuída. O relatório não atribui automaticamente o gargalo ao PSP só porque o PostgreSQL recebeu mais recursos.')
$text.Add('')
$text.Add('Instrumentação: [k6 arrival rate](https://grafana.com/docs/k6/latest/using-k6/scenarios/executors/constant-arrival-rate/), [métricas k6](https://grafana.com/docs/k6/latest/using-k6/metrics/reference/), [estatísticas PostgreSQL 17](https://www.postgresql.org/docs/17/monitoring-stats.html).')
[IO.File]::WriteAllText((Join-Path $Directory 'report.md'),($text -join "`n"))
Write-Host "Relatório: $(Join-Path $Directory 'report.md')"
