# Making a release

1. Set `VERSION` in `build/build.conf`, which everything else uses, and add the version to
   the top of `CHANGELOG.md`.
2. Merge to `main`.
3. Publish a GitHub release with the tag `vVERSION`, for example `v2.0.0`.
4. When the workflow has attached the files, sign the release:
   `go run ./cmd/sign-release VERSION`. Without it, the app doesn't update itself to this
   version. [UPDATE_SIGNING.md](UPDATE_SIGNING.md) explains it.

`release.yml` then builds the packages, installs and starts each on a clean system, and
attaches them to the release. If anything fails, nothing is attached; fix it and run the
workflow again from Actions, with the tag and the system to build for.

| System | File |
|---|---|
| Windows, for one user, no administrator needed | `click-guardian-VERSION-windows-setup.exe` |
| Windows, for every user | `click-guardian-installer.msi` |
| Windows, no installation | `click-guardian-vVERSION-windows-portable.zip` |
| macOS 12 or later, Intel and Apple silicon | `click-guardian-VERSION-mac-universal.dmg` |
| macOS, for the app to update itself | `click-guardian-VERSION-mac-universal.zip` |
| Windows and macOS, the signed list, added in step 4 | `click-guardian-VERSION-update.txt` |
| Ubuntu 22.04, Debian 12 and later | `click-guardian-VERSION-linux-amd64.deb` |
| Fedora | `click-guardian-VERSION-linux-x86_64.rpm` |
| Arch | `click-guardian-VERSION-linux-x86_64.pkg.tar.zst` |
| Other Linux | `click-guardian-VERSION-linux-x86_64.AppImage` |

## Building them yourself

The files go to `dist/release`.

**Windows** needs [WiX 3](https://github.com/wixtoolset/wix3/releases),
[NSIS 3](https://nsis.sourceforge.io) and MinGW-w64:

```cmd
scripts\release-build.bat
```

**Linux** and **macOS**: `bash build/linux/package.sh` and `bash build/darwin/package.sh`.
The Linux script lists what to install at its top.

## Not signed

There is no paid code signing certificate, so Windows SmartScreen and macOS Gatekeeper warn
when the app is first opened.

## The certificate for macOS

Mac releases are signed with a certificate of our own, so that macOS keeps the Accessibility
permission after an update. [MAC_SIGNING.md](MAC_SIGNING.md) says how to make it and where it
is kept.

Without the secrets, the app is signed without a certificate, and the release shows a warning.
Pull requests always are.
