@echo off
REM Builds both programs into dist\dev. For the installers, use release.ps1.
setlocal
cd /d "%~dp0.."
if not exist "dist\dev" mkdir "dist\dev"

echo Building the window...
go build -ldflags "-s -w -H=windowsgui" -o dist\dev\click-guardian.exe .\cmd\click-guardian || exit /b 1
echo Building the background program...
go build -ldflags "-s -w -H=windowsgui" -o dist\dev\click-guardian-background.exe .\cmd\click-guardian-background || exit /b 1

echo Done: dist\dev\click-guardian.exe
