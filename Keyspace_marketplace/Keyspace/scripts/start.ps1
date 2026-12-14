$ErrorActionPreference = 'Stop'
Set-Location (Split-Path $PSScriptRoot -Parent)
function Assert-Exit { if ($LASTEXITCODE -ne 0) { throw "Command failed: $LASTEXITCODE" } }
docker info *> $null
if ($LASTEXITCODE -ne 0) { throw 'Start Docker Desktop first.' }
docker build -t keyspace .; Assert-Exit
docker volume create keyspace-data; Assert-Exit
Write-Host 'Open http://localhost:8080 after the server starts. Ctrl+C stops it.'
docker run --rm -p 127.0.0.1:8080:8080 -e DB_PATH=/data/keyspace.db -v keyspace-data:/data keyspace
Assert-Exit
