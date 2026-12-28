@echo off
REM Builds both programs and opens the window. Settings go to dist\dev\data, so this
REM doesn't touch an installed Click Guardian or its settings.
setlocal
cd /d "%~dp0.."
if exist "dist\dev\click-guardian-background.exe" dist\dev\click-guardian-background.exe --close --data-dir "%CD%\dist\dev\data"
call scripts\build.bat || exit /b 1
start "" dist\dev\click-guardian.exe --data-dir "%CD%\dist\dev\data"
