# rriSwitcher - Windows x64 build script (ASCII-only to avoid encoding issues)
$ErrorActionPreference = 'Stop'
Set-Location -LiteralPath $PSScriptRoot

Write-Host ""
Write-Host "=== Compilation de rriSwitcher ===" -ForegroundColor Cyan
Write-Host ("Dossier : " + $PSScriptRoot)
Write-Host ""

try {
    $ver = & go version 2>&1
    if ($LASTEXITCODE -ne 0) { throw "Go introuvable" }
    Write-Host ("Go detecte : " + $ver) -ForegroundColor Green
} catch {
    Write-Host "ERREUR : Go n'est pas installe ou pas dans le PATH." -ForegroundColor Red
    Write-Host "Installe Go 1.27.x depuis https://go.dev/dl/ puis rouvre PowerShell." -ForegroundColor Yellow
    Write-Host ""
    Read-Host "Appuie sur Entree pour fermer"
    exit 1
}

$env:CGO_ENABLED = '0'
Write-Host "Compilation en cours (1 a 3 minutes au premier essai)..." -ForegroundColor Cyan
Write-Host ""

try {
    go run ./cmd/sourcebundle
    if ($LASTEXITCODE -ne 0) { throw "Archive source indisponible." }
    go build -buildvcs=false -trimpath -tags production -ldflags "-s -w -H=windowsgui" -o rriSwitcher.exe ./cmd/relais
    if ($LASTEXITCODE -ne 0) {
        throw ("La compilation de rriSwitcher a echoue (code " + $LASTEXITCODE + ").")
    }
    $exe = Join-Path $PSScriptRoot "rriSwitcher.exe"
    if (-not (Test-Path -LiteralPath $exe)) {
        throw "rriSwitcher.exe introuvable apres la compilation."
    }
    $size = [math]::Round((Get-Item -LiteralPath $exe).Length / 1MB, 1)
    Write-Host ""
    Write-Host ("OK - rriSwitcher.exe cree (" + $size + " Mo)") -ForegroundColor Green
    Write-Host ("Chemin : " + $exe)
    Write-Host ""
} catch {
    Write-Host ""
    Write-Host "ERREUR de compilation :" -ForegroundColor Red
    Write-Host $_.Exception.Message -ForegroundColor Red
    Write-Host ""
    Write-Host "Copie tout le texte rouge ci-dessus pour le diagnostiquer." -ForegroundColor Yellow
    Write-Host ""
    Read-Host "Appuie sur Entree pour fermer"
    exit 1
}

Read-Host "Appuie sur Entree pour fermer"
