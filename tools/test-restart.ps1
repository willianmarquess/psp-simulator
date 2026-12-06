param(
    [string]$ProjectName = 'psp-simulator-test',
    [string]$BaseUrl = 'http://localhost:18080'
)

$ErrorActionPreference = 'Stop'
$headers = @{ Authorization = 'Bearer simulator-dev-token' }
$scenarioId = $null

docker compose -p $ProjectName up -d --wait app
if ($LASTEXITCODE -ne 0) { throw 'Could not start the isolated test application.' }

try {
    $scenarioBody = @{
        nome = 'Restart persistence verification'
        valor = '7777777.77'
        pagamentoAposSegundos = 15
    } | ConvertTo-Json -Compress
    $scenario = Invoke-RestMethod -Uri "$BaseUrl/simulator/scenarios" -Headers $headers -Method Post -ContentType 'application/json' -Body $scenarioBody -TimeoutSec 5
    $scenarioId = $scenario.id
    $chargeBody = @{
        calendario = @{ expiracao = 120 }
        chave = '123e4567-e12b-12d1-a456-426655440000'
        valor = @{ original = '7777777.77' }
    } | ConvertTo-Json -Depth 4 -Compress
    $charge = Invoke-RestMethod -Uri "$BaseUrl/cob" -Headers $headers -Method Post -ContentType 'application/json' -Body $chargeBody -TimeoutSec 5
    if ($charge.status -ne 'ATIVA') { throw 'Expected an active charge before restart.' }

    docker compose -p $ProjectName stop app
    if ($LASTEXITCODE -ne 0) { throw 'Could not stop the test application.' }
    $restartAt = [DateTimeOffset]::UtcNow
    docker compose -p $ProjectName up -d --wait app
    if ($LASTEXITCODE -ne 0) { throw 'Could not restart the test application.' }

    $deadline = [DateTimeOffset]::UtcNow.AddSeconds(40)
    $completed = $false
    while ([DateTimeOffset]::UtcNow -lt $deadline) {
        $current = Invoke-RestMethod -Uri "$BaseUrl/cob/$($charge.txid)" -Headers $headers -TimeoutSec 5
        if ($current.status -eq 'CONCLUIDA') {
            if ($current.pix.Count -ne 1) { throw 'Expected exactly one persisted payment.' }
            $paidAt = [DateTimeOffset]$current.pix[0].horario
            if ($paidAt -lt $restartAt) { throw 'Payment occurred before restart; this does not verify recovery.' }
            $completed = $true
            break
        }
        Start-Sleep -Milliseconds 200
    }
    if (-not $completed) { throw 'Pending automatic payment was not recovered after restart.' }
    Write-Output 'PASS: pending payment survived application restart and settled exactly once.'
}
finally {
    if ($null -ne $scenarioId) {
        Invoke-RestMethod -Uri "$BaseUrl/simulator/scenarios/$scenarioId" -Headers $headers -Method Delete -TimeoutSec 5 | Out-Null
    }
}
