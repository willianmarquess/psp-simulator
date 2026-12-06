[CmdletBinding()]
param(
    [string]$BaseUrl = 'http://localhost:8080',
    [string]$Token = 'simulator-dev-token',
    [string]$PixKey = '123e4567-e12b-12d1-a456-426655440000',
    [string]$WebhookUrl,
    [string[]]$ScenarioId,
    [switch]$StartDocker,
    [string]$ProjectName = 'psp-simulator',
    [switch]$CreateCharges,
    [switch]$VerifyWebhook,
    [switch]$AllowNoWebhook,
    [switch]$DryRun,
    [string]$CatalogPath = (Join-Path $PSScriptRoot '../scenarios/basicos.json'),
    [string]$OutputPath
)

Set-StrictMode -Version Latest
$ErrorActionPreference = 'Stop'
$BaseUrl = $BaseUrl.TrimEnd('/')
$headers = @{ Authorization = "Bearer $Token" }
$catalog = Get-Content -LiteralPath $CatalogPath -Raw | ConvertFrom-Json -AsHashtable
if ($catalog.versao -ne 1 -or $catalog.cenarios.Count -eq 0) { throw 'Catálogo vazio ou versão não suportada.' }

$selected = @($catalog.cenarios | Where-Object { -not $ScenarioId -or $_.id -in $ScenarioId })
if ($ScenarioId) {
    foreach ($id in $ScenarioId) {
        if (-not @($selected | Where-Object { $_.id -eq $id }).Count) { throw "Cenário inexistente: $id" }
    }
}
if ($selected.Count -eq 0) { throw 'Nenhum cenário selecionado.' }
$seenIds = @{}
$seenAmounts = @{}
foreach ($entry in $selected) {
    if ($seenIds.ContainsKey($entry.id) -or $seenAmounts.ContainsKey($entry.configuracao.valor)) { throw 'Há IDs ou valores repetidos no catálogo.' }
    $seenIds[$entry.id] = $true
    $seenAmounts[$entry.configuracao.valor] = $true
    $total = [decimal]::Parse($entry.cobranca.valor.original, [cultureinfo]::InvariantCulture)
    if ($entry.cobranca.valor.ContainsKey('retirada')) {
        foreach ($group in $entry.cobranca.valor.retirada.Values) { $total += [decimal]::Parse($group.valor, [cultureinfo]::InvariantCulture) }
    }
    if ($total -ne [decimal]::Parse($entry.configuracao.valor, [cultureinfo]::InvariantCulture)) { throw "Total da cobrança difere do valor do cenário $($entry.id)." }
}

$probe = $null
if ($VerifyWebhook) {
    if ($AllowNoWebhook) { throw 'VerifyWebhook e AllowNoWebhook não podem ser combinados.' }
    $probe = $selected | Where-Object { $_.configuracao.ContainsKey('pagamentoAposSegundos') -and -not $_.configuracao.ContainsKey('devolucaoEspontanea') } | Select-Object -First 1
    if ($null -eq $probe) { throw 'Selecione um cenário com pagamentoAposSegundos para verificar o webhook.' }
}

if ($DryRun) {
    # This branch performs no Docker calls, HTTP requests or file writes.
    [pscustomobject]@{
        versao = $catalog.versao
        baseUrl = $BaseUrl
        chave = $PixKey
        webhookUrl = $WebhookUrl
        cenarios = @($selected | ForEach-Object { [pscustomobject]@{ id = $_.id; valor = $_.configuracao.valor; configuracao = $_.configuracao; cobranca = $_.cobranca } })
    } | ConvertTo-Json -Depth 30
    return
}

function Invoke-Simulator {
    param([string]$Method, [string]$Path, [object]$Body)
    $options = @{ Uri = "$BaseUrl$Path"; Method = $Method; Headers = $headers; TimeoutSec = 10 }
    if ($null -ne $Body) { $options.ContentType = 'application/json'; $options.Body = ($Body | ConvertTo-Json -Depth 30 -Compress) }
    try { return Invoke-RestMethod @options }
    catch { throw "Falha em $Method $Path. $($_.ErrorDetails.Message) $($_.Exception.Message)" }
}

function New-PresetCharge {
    param([hashtable]$Entry)
    # Clone the template; the catalog remains reusable for another receiver/key.
    $body = $Entry.cobranca | ConvertTo-Json -Depth 30 | ConvertFrom-Json -AsHashtable
    $body.chave = $PixKey
    return Invoke-Simulator -Method Post -Path '/cob' -Body $body
}

if ($StartDocker) {
    $apiUri = [uri]$BaseUrl
    if (-not $apiUri.IsAbsoluteUri -or $apiUri.Scheme -ne 'http' -or $apiUri.Host -notin @('localhost', '127.0.0.1')) { throw 'StartDocker exige BaseUrl HTTP local.' }
    # Preserve the caller's environment; additions apply only to this Compose invocation.
    $savedPort = $env:PSP_HTTP_PORT
    $savedHosts = $env:PSP_WEBHOOK_ALLOWED_HOSTS
    $savedHTTP = $env:PSP_WEBHOOK_ALLOW_HTTP
    try {
        $env:PSP_HTTP_PORT = [string]$apiUri.Port
        if ($WebhookUrl) {
            $callbackUri = [uri]$WebhookUrl
            $env:PSP_WEBHOOK_ALLOWED_HOSTS = (@($savedHosts -split ',' | Where-Object { $_ }) + $callbackUri.DnsSafeHost | Select-Object -Unique) -join ','
            if ($callbackUri.Scheme -eq 'http') { $env:PSP_WEBHOOK_ALLOW_HTTP = 'true' }
        }
        Push-Location (Split-Path $PSScriptRoot -Parent)
        try {
            docker compose -p $ProjectName up --build -d --wait app
            if ($LASTEXITCODE -ne 0) { throw 'Não foi possível iniciar o simulador no Docker.' }
        }
        finally { Pop-Location }
    }
    finally {
        $env:PSP_HTTP_PORT = $savedPort
        $env:PSP_WEBHOOK_ALLOWED_HOSTS = $savedHosts
        $env:PSP_WEBHOOK_ALLOW_HTTP = $savedHTTP
    }
}

Invoke-Simulator -Method Get -Path '/readyz' | Out-Null
$keyPath = [uri]::EscapeDataString($PixKey)
$registeredUrl = $null
if ($WebhookUrl) {
    Invoke-Simulator -Method Put -Path "/webhook/$keyPath" -Body @{ webhookUrl = $WebhookUrl } | Out-Null
}
if ($WebhookUrl -or -not $AllowNoWebhook) {
    try { $registration = Invoke-Simulator -Method Get -Path "/webhook/$keyPath" }
    catch { throw 'Cadastre seu webhook com -WebhookUrl. Para somente carregar o catálogo sem destino, use explicitamente -AllowNoWebhook.' }
    $registeredUrl = $registration.webhookUrl
    if ($WebhookUrl -and $registeredUrl -ne $WebhookUrl) { throw 'O webhook consultado difere do destino informado.' }
}

$applied = @()
foreach ($entry in $selected) {
    $saved = Invoke-Simulator -Method Post -Path '/simulator/scenarios' -Body $entry.configuracao
    $created = $null
    if ($CreateCharges) { $created = New-PresetCharge -Entry $entry }
    $applied += [pscustomobject]@{ id = $entry.id; valor = $entry.configuracao.valor; scenarioId = $saved.id; cobranca = $created }
    Write-Host "Aplicado: $($entry.id) — R$ $($entry.configuracao.valor)"
}

$verification = $null
if ($VerifyWebhook) {
    # Deliberately create one real test charge. DONE means the configured URL
    # acknowledged the POST with HTTP 2xx; this is more than checking registration.
    $charge = New-PresetCharge -Entry $probe
    $deadline = [DateTimeOffset]::UtcNow.AddSeconds(45)
    $eventJob = $null
    do {
        $current = Invoke-Simulator -Method Get -Path "/cob/$($charge.txid)"
        if ($current.status -eq 'CONCLUIDA') {
            $e2e = $current.pix[0].endToEndId
            # Invoke-RestMethod emits a JSON array as one pipeline object.
            # Assign directly so Where-Object iterates jobs, not a nested array.
            $jobs = Invoke-Simulator -Method Get -Path '/simulator/jobs'
            $eventJob = $jobs | Where-Object { $_.tipo -eq 'WEBHOOK' -and $_.referencia -eq "received:$e2e" } | Select-Object -First 1
            if ($eventJob -and $eventJob.status -eq 'DONE') { break }
            if ($eventJob -and $eventJob.status -eq 'FAILED') { throw "Callback falhou: $($eventJob.erro)" }
        }
        Start-Sleep -Milliseconds 200
    } while ([DateTimeOffset]::UtcNow -lt $deadline)
    if (-not $eventJob -or $eventJob.status -ne 'DONE') { throw 'Webhook não foi confirmado em 45 segundos. Confira GET /simulator/jobs e a conectividade do gateway.' }
    $verification = [pscustomobject]@{ txid = $charge.txid; endToEndId = $e2e; jobId = $eventJob.id; status = 'CALLBACK_ACEITO_HTTP_2XX' }
    Write-Host "Webhook confirmado: evento $($eventJob.id), Pix $e2e."
}

$callbackUrl = $null
if ($registeredUrl) {
    $callbackUri = [System.UriBuilder]::new($registeredUrl)
    $callbackUri.Path = $callbackUri.Path.TrimEnd('/') + '/pix'
    $callbackUrl = $callbackUri.Uri.AbsoluteUri
}
$report = [pscustomobject]@{ versao = $catalog.versao; baseUrl = $BaseUrl; chave = $PixKey; webhookUrl = $registeredUrl; callbackUrl = $callbackUrl; aplicados = $applied; verificacaoWebhook = $verification }
$reportJson = $report | ConvertTo-Json -Depth 30
if ($OutputPath) {
    $target = [System.IO.Path]::GetFullPath($OutputPath)
    $directory = Split-Path $target -Parent
    [System.IO.Directory]::CreateDirectory($directory) | Out-Null
    [System.IO.File]::WriteAllText($target, $reportJson)
    Write-Host "Relatório salvo em $target"
}
$reportJson
