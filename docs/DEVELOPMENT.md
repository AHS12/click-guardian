# Development Guide

## Project Structure

```
cmd/click-guardian/             The window's program
cmd/click-guardian-background/  The background program: mouse filter and tray icon
internal/gui/                   The window (Fyne)
internal/background/            What the background program does
internal/hooks/                 The mouse filter for each system
internal/ipc/                   How the two programs talk
internal/supervise/             Starting at sign-in and after a crash, for each system
internal/config, logger, version
pkg/platform/                   Message boxes and system details
build/windows, darwin, linux    Installers and packages
scripts/                        Build scripts for development and Windows releases
.github/workflows/              Tests, packages and releases
```

[How the two programs run](SINGLE_INSTANCE.md) explains the split.

---

## Installation & Building

### Prerequisites

- **Go 1.24.1 or later** ([download](https://go.dev/dl/))
- **A C compiler**, which Fyne needs (see [Build](BUILD.md))

#### Recommended Development Environment: MSYS2

For the best experience building Fyne apps with CGO on Windows, use the [MSYS2](https://www.msys2.org/) environment:

1. **Install MSYS2**  
   Download and install from [msys2.org](https://www.msys2.org/).

2. **Open the correct terminal**  
   After installation, **do not use the default MSYS terminal**.  
   Instead, open **“MSYS2 MinGW 64-bit”** from the Start menu.

3. **Update MSYS2 and install required packages:**  
   Run the following commands in the MinGW 64-bit terminal:

   ```sh
   pacman -Syu
   pacman -S git mingw-w64-x86_64-toolchain mingw-w64-x86_64-go
   ```

4. **Add Go to your PATH:**  
   To ensure Go binaries are available, add this to your shell profile:

   ```sh
   echo "export PATH=\$PATH:~/Go/bin" >> ~/.bashrc
   ```

5. **(Optional) Add MSYS2 tools to Windows PATH:**  
   To use the compiler from other terminals or editors (like VSCode), add the following to your Windows system PATH:

   ```
   C:\msys64\mingw64\bin
   ```

   - Open “Edit the system environment variables” → Advanced → Environment Variables → Edit `Path`.

6. **Install Fyne dependencies:**  
   Follow the [Fyne Getting Started guide](https://docs.fyne.io/started/) for any additional setup.

---

**Tip:**  
If you encounter build issues, ensure you are using the **MinGW 64-bit** terminal and that both Go and the C toolchain are available in your PATH.

### Quick Start

1. **Clone the repository:**

   ```bash
   git clone https://github.com/AHS12/click-guardian
   cd click-guardian
   ```

2. **Install dependencies:**

   ```bash
   go mod tidy
   ```

3. **Build and run:**

   ```bash
   # Quick development build and run
   scripts\dev.bat

   #dev build
   scripts\build.bat

   # Production build
   scripts\release-build.bat
   ```

### VSCode Setup

**Recommended:** Open the workspace file for optimal configuration:

```
File → Open Workspace from File → click-guardian.code-workspace
```

This workspace file includes:

- Go-specific settings optimized for CGO and Fyne
- Platform-specific build constraints
- Recommended extensions for Go and C++ development
- Troubleshooting configurations for cross-platform dependencies

**Troubleshooting VSCode Issues:**

- Run `scripts\troubleshoot.bat` for automated diagnosis
- See `docs/VSCODE_SETUP.md` for detailed solutions
- Reload window: `Ctrl+Shift+P` → "Developer: Reload Window"

See [Build](BUILD.md) for other systems and [Release](RELEASE_BUILD.md) for installers.

## Development Tips

- **Use `scripts/dev.bat`** for quick testing during development
- **All builds output to `dist/`** (git ignored)
- **Open the `.code-workspace` file** instead of the folder for best VSCode experience
- `click-guardian-background --version` and `--data-dir DIR` help when testing

## Updating Fyne

On Windows, `internal/gui/smooth` draws the window at the screen's refresh rate instead of
Fyne's fixed 60 frames a second. It calls three internal functions of Fyne's loop, so after
updating Fyne, check that `internal/driver/glfw/loop.go` still works the same way, then start
and stop protection and open Settings. If the build fails on one of those functions, it was
renamed or removed.

## Icon Management

The application uses SVG and ICO icons that are converted to Go resources using `fyne bundle`:

```bash
# Regenerate main app icon resource (SVG)
fyne bundle -pkg resources -o internal/gui/resources/icon_resource.go assets/icon-modern-shield-solid.svg
```

The tray icon is `internal/background/icon/tray.ico` and `tray.png`, built in directly.
`build/appicon.png` is the same picture at 1024 px, for macOS.
