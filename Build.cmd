@echo off
cd /d "%~dp0"
set CGO_ENABLED=0
echo === Compilation de rriSwitcher ===
go version
if errorlevel 1 (
  echo ERREUR: Go introuvable. Installe Go depuis https://go.dev/dl/
  pause
  exit /b 1
)
echo Compilation en cours...
go run ./cmd/sourcebundle
if errorlevel 1 exit /b 1
go build -buildvcs=false -trimpath -tags production -ldflags "-s -w -H=windowsgui" -o rriSwitcher.exe ./cmd/relais
if errorlevel 1 (
  echo ERREUR: compilation echouee.
  pause
  exit /b 1
)
echo OK - rriSwitcher.exe cree
dir rriSwitcher.exe
pause
