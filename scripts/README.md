# Scripts

| Script | What it does |
|---|---|
| `dev.bat` | Builds and opens the app with its own settings, apart from an installed one |
| `build.bat`, `build.sh` | Build both programs into `dist/dev` |
| `release.ps1` (or `release-build.bat`) | Builds the Windows installers into `dist\release` |
| `troubleshoot.bat` | Checks the Go and C compiler setup |

The Linux and macOS packages are built by `build/linux/package.sh` and
`build/darwin/package.sh`. See [Build](../docs/BUILD.md) and
[Release](../docs/RELEASE_BUILD.md).
