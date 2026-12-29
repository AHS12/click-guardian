Unicode true
; The setup program: installs for the current user only, so it needs no administrator.
; Built by scripts\release.ps1, which passes VERSION, FILES and OUT.

!define NAME "Click Guardian"
!define UNINSTALL_KEY "Software\Microsoft\Windows\CurrentVersion\Uninstall\ClickGuardian"
!define MSI_UPGRADE_CODE "{D900466F-5E04-43C5-B7F4-CBEB7CE26BCE}"

!include "MUI2.nsh"
!include "LogicLib.nsh"
!include "FileFunc.nsh"

Name "${NAME}"
OutFile "${OUT}"
InstallDir "$LOCALAPPDATA\Programs\${NAME}"
InstallDirRegKey HKCU "${UNINSTALL_KEY}" "InstallLocation"
RequestExecutionLevel user
ManifestDPIAware true
SetCompressor /SOLID lzma

VIProductVersion "${VERSION}.0"
VIAddVersionKey "CompanyName" "Click Guardian Project"
VIAddVersionKey "FileDescription" "${NAME} Setup"
VIAddVersionKey "FileVersion" "${VERSION}"
VIAddVersionKey "ProductVersion" "${VERSION}"
VIAddVersionKey "ProductName" "${NAME}"
VIAddVersionKey "LegalCopyright" "Azizul Hakim"

!define MUI_ICON "app-icon.ico"
!define MUI_UNICON "app-icon.ico"
!define MUI_ABORTWARNING
!define MUI_FINISHPAGE_RUN "$INSTDIR\click-guardian.exe"

!insertmacro MUI_PAGE_WELCOME
!insertmacro MUI_PAGE_LICENSE "..\..\LICENSE.txt"
!insertmacro MUI_PAGE_DIRECTORY
!insertmacro MUI_PAGE_INSTFILES
!insertmacro MUI_PAGE_FINISH
!insertmacro MUI_UNPAGE_CONFIRM
!insertmacro MUI_UNPAGE_INSTFILES
!insertmacro MUI_LANGUAGE "English"

Var update ; the app is updating itself, and wants to be opened again
Var options ; whether protection was on

Function .onInit
  ${GetParameters} $0
  ClearErrors
  ${GetOptions} $0 "/UPDATE" $1
  ${IfNot} ${Errors}
    StrCpy $update 1
    StrCpy $options "--stopped"
  ${EndIf}
  ClearErrors
  ${GetOptions} $0 "/PROTECT" $1
  ${IfNot} ${Errors}
    StrCpy $options "--auto-protect"
  ${EndIf}
  ClearErrors

  ; The MSI installs for the whole computer, in another folder. Side by side the two
  ; would share settings and get in each other's way.
  System::Call 'msi::MsiEnumRelatedProductsW(w "${MSI_UPGRADE_CODE}", i 0, i 0, w .r1) i .r0'
  ${If} $0 == 0
    ${If} ${Silent}
      SetErrorLevel 2
      Abort
    ${EndIf}
    MessageBox MB_OKCANCEL|MB_ICONINFORMATION "${NAME} is already installed from its MSI installer. Setup will remove that one first, which needs an administrator. Your settings are kept." IDOK +2
    Abort
    nsExec::Exec 'taskkill /F /IM click-guardian.exe'
    Pop $0
    nsExec::Exec 'taskkill /F /IM click-guardian-background.exe'
    Pop $0
    ExecWait 'msiexec /x $1 /passive' $0
    ${If} $0 != 0
      MessageBox MB_OK|MB_ICONSTOP "The installed version could not be removed. Remove it in Windows Settings, then run Setup again."
      Abort
    ${EndIf}
  ${EndIf}
FunctionEnd

Function .onInstFailed
  ${If} $update == 1
    Exec '"$INSTDIR\click-guardian.exe" $options'
  ${EndIf}
FunctionEnd

; The app is always running in the tray, and files in use can't be replaced.
!macro CloseApp argument
  ${If} ${FileExists} "$INSTDIR\click-guardian-background.exe"
    nsExec::Exec '"$INSTDIR\click-guardian-background.exe" ${argument}'
    Pop $0
  ${EndIf}
  nsExec::Exec 'taskkill /F /IM click-guardian.exe'
  Pop $0
  nsExec::Exec 'taskkill /F /IM click-guardian-background.exe'
  Pop $0
  Sleep 500
!macroend

Section
  !insertmacro CloseApp "--close"
  SetOutPath $INSTDIR
  ; Only a first install adds this, so an update does not bring back a shortcut that
  ; the user removed.
  ${IfNot} ${FileExists} "$INSTDIR\uninstall.exe"
    CreateShortcut "$DESKTOP\${NAME}.lnk" "$INSTDIR\click-guardian.exe"
  ${EndIf}
  File "${FILES}\click-guardian.exe"
  File "${FILES}\click-guardian-background.exe"
  File "..\..\LICENSE.txt"
  CreateShortcut "$SMPROGRAMS\${NAME}.lnk" "$INSTDIR\click-guardian.exe"

  WriteUninstaller "$INSTDIR\uninstall.exe"
  WriteRegStr HKCU "${UNINSTALL_KEY}" "DisplayName" "${NAME}"
  WriteRegStr HKCU "${UNINSTALL_KEY}" "DisplayVersion" "${VERSION}"
  WriteRegStr HKCU "${UNINSTALL_KEY}" "Publisher" "Click Guardian Project"
  WriteRegStr HKCU "${UNINSTALL_KEY}" "URLInfoAbout" "https://github.com/AHS12/click-guardian"
  WriteRegStr HKCU "${UNINSTALL_KEY}" "DisplayIcon" "$INSTDIR\click-guardian.exe"
  WriteRegStr HKCU "${UNINSTALL_KEY}" "InstallLocation" "$INSTDIR"
  WriteRegStr HKCU "${UNINSTALL_KEY}" "UninstallString" '"$INSTDIR\uninstall.exe"'
  WriteRegStr HKCU "${UNINSTALL_KEY}" "QuietUninstallString" '"$INSTDIR\uninstall.exe" /S'
  WriteRegDWORD HKCU "${UNINSTALL_KEY}" "NoModify" 1
  WriteRegDWORD HKCU "${UNINSTALL_KEY}" "NoRepair" 1
  ${GetSize} "$INSTDIR" "/S=0K" $0 $1 $2
  WriteRegDWORD HKCU "${UNINSTALL_KEY}" "EstimatedSize" $0
  ${If} $update == 1
    Exec '"$INSTDIR\click-guardian.exe" $options'
  ${EndIf}
SectionEnd

Section "Uninstall"
  !insertmacro CloseApp "--uninstall"
  ; Only our own files, in case someone installed into a folder they use. Settings live
  ; in the user's own folder and are kept.
  Delete "$INSTDIR\click-guardian.exe"
  Delete "$INSTDIR\click-guardian-background.exe"
  Delete "$INSTDIR\LICENSE.txt"
  Delete "$INSTDIR\uninstall.exe"
  RMDir "$INSTDIR"
  Delete "$SMPROGRAMS\${NAME}.lnk"
  Delete "$DESKTOP\${NAME}.lnk"
  DeleteRegKey HKCU "${UNINSTALL_KEY}"
SectionEnd
