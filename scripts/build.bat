@echo off
REM Builds both programs into dist\dev. For the installers, use release.ps1.
setlocal
cd /d "%~dp0.."
if not exist "dist\dev" mkdir "dist\dev"
for /f "tokens=2 delims==" %%v in ('findstr /b "VERSION=" build\build.conf') do set VERSION=%%v
set FLAGS=-s -w -H=windowsgui -X click-guardian/internal/version.Version=%VERSION%-dev

echo Building the window...
go build -ldflags "%FLAGS%" -o dist\dev\click-guardian.exe .\cmd\click-guardian || exit /b 1
echo Building the background program...
go build -ldflags "%FLAGS%" -o dist\dev\click-guardian-background.exe .\cmd\click-guardian-background || exit /b 1

echo Done: dist\dev\click-guardian.exe
