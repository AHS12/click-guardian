# Windows installers

`scripts\release.ps1` builds both. See [Release](RELEASE_BUILD.md) for what it needs.

| | Setup program | MSI |
|---|---|---|
| Source | `build/windows/installer.nsi` (NSIS) | `build/windows/click-guardian.wxs` (WiX 3) |
| For | The current user | Every user |
| Administrator | Not needed | Needed |
| Folder | `%LOCALAPPDATA%\Programs\Click Guardian` | `C:\Program Files (x86)\Click Guardian` |
| Without a window | `/S` | `msiexec /i FILE /qn` |

- **Updating:** installing a newer version replaces the old one. The MSI has the same
  upgrade code as version 1, so it replaces that too. Never change that code.
- **From the app:** the About page runs the setup program with `/S /UPDATE`, and `/PROTECT` if
  protection is on. It then opens the app again. The app updates itself only if
  `uninstall.exe` is beside it, and only from a release whose tag is newer.
- **Both at once:** the setup program finds an installed MSI and offers to remove it first.
- **Settings** are kept when updating and when uninstalling.
- **Uninstalling** also removes the scheduled task that starts the app.
