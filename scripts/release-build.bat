@echo off
REM Builds the MSI, the setup program and the portable zip into dist\release.
powershell -NoProfile -ExecutionPolicy Bypass -File "%~dp0release.ps1"
