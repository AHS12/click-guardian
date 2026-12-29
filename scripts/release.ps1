# Builds everything Windows needs for a release into dist\release:
#   click-guardian-installer.msi                     for every user, asks for an administrator
#   click-guardian-VERSION-windows-setup.exe         for one user, no administrator needed
#   click-guardian-vVERSION-windows-portable.zip     no installation
# Needs Go, gcc and windres (MinGW-w64), WiX 3 and NSIS. The version is in build\build.conf.
$ErrorActionPreference = 'Stop'
Set-Location (Split-Path $PSScriptRoot)

function Invoke-Tool {
    $tool, $rest = $args
    & $tool @rest
    if ($LASTEXITCODE -ne 0) { throw "$tool failed with code $LASTEXITCODE" }
}
function Find-Tool($name, $folders) {
    $found = Get-Command $name -ErrorAction SilentlyContinue
    if ($found) { return $found.Source }
    foreach ($f in $folders) { if ($f -and (Test-Path "$f\$name.exe")) { return "$f\$name.exe" } }
    throw "$name was not found. See docs\RELEASE_BUILD.md for what to install."
}

$version = ((Get-Content build\build.conf) -match '^VERSION=')[0] -replace '^VERSION=', ''
if ($version -notmatch '^\d+\.\d+\.\d+$') { throw "VERSION in build\build.conf is '$version', not like 2.0.0" }
$commit = Invoke-Tool git rev-parse --short HEAD
$out = 'dist\release'
$files = "$out\files"
if (Test-Path $out) { Remove-Item -Recurse -Force $out }
New-Item -ItemType Directory -Force $files | Out-Null

# MinGW first, so its tools find their own files and not another gcc's. MinGW may have a
# Go of its own, so ours is looked up before.
$go = (Get-Command go).Source
if (Test-Path C:\msys64\mingw64\bin\gcc.exe) { $env:PATH = "C:\msys64\mingw64\bin;$env:PATH" }
$env:CGO_ENABLED = '1'
$flags = "-s -w -H=windowsgui -X click-guardian/internal/version.Version=$version -X click-guardian/internal/version.GitCommit=$commit -X 'click-guardian/internal/version.BuildTime=$(Get-Date -Format 'yyyy-MM-dd HH:mm')'"

# Icon, version and manifest go into each program through a .syso file
(Get-Content -Raw -Encoding utf8 build\windows\app-manifest.xml).Replace('@VERSION@', $version) | Set-Content -Encoding utf8 "$out\manifest.xml"
foreach ($program in 'click-guardian', 'click-guardian-background') {
    $description = if ($program -eq 'click-guardian') { 'Click Guardian' } else { 'Click Guardian (background)' }
    $syso = "cmd/$program/resource_windows_amd64.syso"
    try {
        @(
            "#define VERSION_NUMBERS $($version -replace '\.', ','),0"
            "#define VERSION_TEXT `"$version`""
            "#define PROGRAM `"$program`""
            "#define DESCRIPTION `"$description`""
        ) | Set-Content -Encoding ascii "$out\version.h"
        Invoke-Tool windres -I dist/release -I build/windows build/windows/app.rc -O coff -o $syso
        Invoke-Tool $go build -trimpath -ldflags $flags -o "$files\$program.exe" ".\cmd\$program"
    } finally {
        Remove-Item $syso -ErrorAction SilentlyContinue
    }
}
Remove-Item "$out\version.h", "$out\manifest.xml"
Copy-Item LICENSE.txt $files

Compress-Archive -Path "$files\*" -DestinationPath "$out\click-guardian-v$version-windows-portable.zip"

$wix = @("$env:WIX\bin", "${env:ProgramFiles(x86)}\WiX Toolset v3.14\bin", "${env:ProgramFiles(x86)}\WiX Toolset v3.11\bin")
$object = "$out\click-guardian.wixobj"
Invoke-Tool (Find-Tool candle $wix) -nologo -ext WixUtilExtension "-dVersion=$version" "-dFiles=$files" -o $object build\windows\click-guardian.wxs
Invoke-Tool (Find-Tool light $wix) -nologo -ext WixUtilExtension -ext WixUIExtension -spdb -o "$out\click-guardian-installer.msi" $object
Remove-Item $object

$nsis = Find-Tool makensis @("${env:ProgramFiles(x86)}\NSIS", "$env:ProgramFiles\NSIS")
Invoke-Tool $nsis /V2 "/DVERSION=$version" "/DFILES=$((Resolve-Path $files).Path)" "/DOUT=$((Resolve-Path $out).Path)\click-guardian-$version-windows-setup.exe" build\windows\installer.nsi

Get-ChildItem $out -File | Select-Object Name, @{n = 'MB'; e = { [math]::Round($_.Length / 1MB, 1) } } | Format-Table
