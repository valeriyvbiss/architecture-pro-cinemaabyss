[CmdletBinding()]
param(
    [int]$Port = 8000,
    [string]$Address = '127.0.0.1',
    [switch]$NoBrowser
)

# Bump this on every edit: it tells you which copy of the script is running.
$ScriptVersion = '1.4.0'

Write-Host "serve-docs.ps1 v$ScriptVersion"

$ErrorActionPreference = 'Stop'
Set-Location -LiteralPath $PSScriptRoot

Write-Host "Script path : $PSCommandPath"
Write-Host "Working dir : $PWD"

$venvPython = Join-Path $PSScriptRoot '.venv\Scripts\python.exe'

if (-not (Test-Path -LiteralPath $venvPython)) {
    Write-Host 'Creating virtual environment...'
    if (Get-Command py -ErrorAction SilentlyContinue) {
        py -3 -m venv .venv
    }
    else {
        python -m venv .venv
    }
}

& $venvPython -m pip install --upgrade pip

$requirements = Join-Path $PSScriptRoot 'requirements.txt'
if (-not (Test-Path -LiteralPath $requirements)) {
    Write-Host "requirements.txt not found, creating $requirements"
    'mkdocs>=1.6,<2' | Set-Content -LiteralPath $requirements -Encoding ASCII
}

Write-Host "Using requirements: $requirements"
& $venvPython -m pip install -r $requirements
if ($LASTEXITCODE -ne 0) {
    throw "pip install failed (exit $LASTEXITCODE) for $requirements"
}

$config = Join-Path $PSScriptRoot 'mkdocs.yml'
if (-not (Test-Path -LiteralPath $config)) {
    throw "mkdocs.yml not found in $PSScriptRoot"
}

$hookFile = Join-Path $PSScriptRoot 'hooks\plantuml_fence.py'
if (-not (Test-Path -LiteralPath $hookFile)) {
    throw "PlantUML hook not found: $hookFile"
}

# Quiet native calls: stderr must not become a terminating error.
$prevEap = $ErrorActionPreference
$ErrorActionPreference = 'Continue'
& $venvPython -c "import mkdocs" *> $null
$probeExit = $LASTEXITCODE
$ErrorActionPreference = $prevEap

if ($probeExit -ne 0) {
    throw "mkdocs is not importable in $venvPython"
}

$url = "http://${Address}:${Port}/"
Write-Host "Serving     : $url"
Write-Host "Config      : $config"
Write-Host "Hook        : $hookFile"

# Wait until the dev server actually listens, then open the browser once.
$opener = $null
if (-not $NoBrowser) {
    $opener = Start-Job -ScriptBlock {
        param($Url, $Address, $Port)

        for ($i = 0; $i -lt 120; $i++) {
            Start-Sleep -Milliseconds 500
            $client = $null
            try {
                $client = New-Object System.Net.Sockets.TcpClient
                $client.Connect($Address, $Port)
                $client.Close()
                Start-Process $Url
                return
            }
            catch {
                if ($client) { $client.Dispose() }
            }
        }
    } -ArgumentList $url, $Address, $Port
}

try {
    & $venvPython -m mkdocs serve -f $config --dev-addr "${Address}:${Port}"
}
finally {
    if ($opener) {
        Stop-Job $opener -ErrorAction SilentlyContinue
        Remove-Job $opener -Force -ErrorAction SilentlyContinue
    }
}