# Building Click Guardian

Click Guardian is two programs that belong in the same folder:

| Program | What it does |
|---|---|
| `click-guardian` | The window. It only runs while it is open. |
| `click-guardian-background` | The mouse filter and the tray icon. It keeps running. |

## What you need

- Go 1.24.1 or later
- A C compiler, for the window:
  - **Windows:** MinGW-w64, for example from [MSYS2](https://www.msys2.org/)
  - **macOS:** `xcode-select --install`
  - **Ubuntu, Debian:** `sudo apt-get install build-essential pkg-config libgl1-mesa-dev xorg-dev libwayland-dev libxkbcommon-dev`

## Build and run

```cmd
scripts\dev.bat
```

```bash
scripts/build.sh && dist/dev/click-guardian --data-dir "$PWD/dist/dev/data"
```

`--data-dir` keeps settings, logs and the startup entry apart from an installed copy.

## Test

```bash
go vet ./...
go test ./...
```

On Linux, `sudo CLICK_GUARDIAN_UINPUT=1 go test ./internal/hooks` also tests the filter with
a virtual mouse. It takes over the computer's own mice while it runs.

The macOS code can only be compiled on a Mac. Pull requests build and test on all three.

For the installers, see [Release](RELEASE_BUILD.md).
