param([switch]$Browser)
$ErrorActionPreference = 'Stop'
Set-Location (Split-Path $PSScriptRoot -Parent)
function Assert-Exit { if ($LASTEXITCODE -ne 0) { throw "Command failed: $LASTEXITCODE" } }
$Name = 'keyspace-check-' + ([Guid]::NewGuid().ToString('N').Substring(0,8))
$OldUrl = $env:MARKETPLACE_URL
try {
    docker info *> $null; Assert-Exit
    docker build -t keyspace .; Assert-Exit
    docker run -d --name $Name -p 127.0.0.1:18766:8080 keyspace; Assert-Exit
    $env:MARKETPLACE_URL = 'http://127.0.0.1:18766'
    $Ready = $false
    for ($i=0; $i -lt 30; $i++) {
        try { $Ready = (Invoke-RestMethod "$env:MARKETPLACE_URL/api/health" -TimeoutSec 2).status -eq 'ok' } catch {}
        if ($Ready) { break }; Start-Sleep -Seconds 1
    }
    if (-not $Ready) { throw 'Server did not become ready on port 18766.' }
    npm ci --prefix frontend; Assert-Exit
    npm run build --prefix frontend; Assert-Exit
    npm run test:integration --prefix frontend; Assert-Exit
    if ($Browser) { python tests/browser_smoke.py; Assert-Exit }
    Write-Host 'Verification passed for the checks executed.' -ForegroundColor Green
    if (-not $Browser) { Write-Host 'Browser test not run. Use -Browser after installing Playwright.' }
} finally {
    docker logs $Name 2>$null
    docker rm -f $Name 2>$null
    $env:MARKETPLACE_URL = $OldUrl
}
