# Click Guardian

A small tray app for Windows, macOS and Linux that blocks accidental double clicks from worn
mice. Written in Go, with a Fyne window.

## Commands

Run these from the repository root. On Windows, `make` runs the scripts in `scripts/`,
which also work without it.

| Command | Does |
|---|---|
| `make dev` | Builds and opens the app, with settings of its own in `dist/dev/data` |
| `make build` | Builds both programs into `dist/dev` |
| `make test` | `go vet` and every test. Run this before calling work done |
| `make release` | Builds this system's installers into `dist/release` |
| `gofmt -l cmd internal pkg` | Lists unformatted files; CI fails if there are any |
| `bash scripts/check-version.sh` | Checks that the changelog starts with the app's version |

The window needs a C compiler; [docs/BUILD.md](docs/BUILD.md) says which.

## How the code is arranged

There are two programs, which belong in the same folder:

- `cmd/click-guardian` is the window (`internal/gui`). It runs only while it is open.
- `cmd/click-guardian-background` filters the mouse, shows the tray icon, and keeps the
  settings and the log (`internal/background`). It keeps running.

They exchange lines of JSON over a local socket (`internal/ipc`).
[docs/SINGLE_INSTANCE.md](docs/SINGLE_INSTANCE.md) explains how there is only ever one of
each, and how the system starts protection again after a crash (`internal/supervise`).

- `internal/hooks` is the mouse filter. Windows has its own rules in `hook_windows.go`;
  macOS and Linux share `filter.go`.
- `internal/gui/style` holds every colour and the animations, `components` the widgets, and
  `panels` the pages.
- `build/` holds each system's packages, and `third_party/` a changed copy of the tray library.
- `cmd/sign-release` is a tool for the maintainer and not part of the app
  ([docs/UPDATE_SIGNING.md](docs/UPDATE_SIGNING.md)).

## Rules that are easy to break

- **The Windows filter is proven.** People have relied on it since version 1. Change
  `hook_windows.go` only when the task is about it, and read the `mouse-filter` skill first.
- **Keep the background program small.** It takes about 4 MB. It must not import Fyne, or
  anything that brings in Go's `crypto` packages, which cost 32 MB on Windows. A test
  checks the second; [third_party/README.md](third_party/README.md) explains it.
- **Try builds with `--data-dir`.** Without it, a build uses the settings and startup entry
  of the installed app. `make dev` passes it.
- **Don't run the installers on someone's own computer** unless they ask: they replace the
  installed app. CI installs and starts them on clean machines.
- **Fyne memory.** Each `container.NewThemeOverride` loads fonts of its own, so never make
  one per row or per update. Fade with `style.Shade`: Fyne caches text for each colour.
- **Fyne's drawing loop.** `internal/gui/smooth` calls internal functions of
  Fyne. Read "Updating Fyne" in [docs/DEVELOPMENT.md](docs/DEVELOPMENT.md) before changing
  Fyne's version.
- **Systems.** Files ending in `_windows.go`, `_darwin.go` or `_linux.go` build only there.
  The macOS code uses cgo and compiles only on a Mac, so CI is what checks it.
- **The version** is in `build/build.conf`, and builds take it from there. Don't write it
  anywhere else but the changelog.
- **Privacy.** The app goes online only when someone presses the update button on the About
  page (`internal/update`, used only by the window). Don't add any other connection without
  asking.

## Style

Match the code around you. Comments are few and say why, not what. Words on screen and in
the changelog are plain language for people who don't write software.

## Git

Commit or push only when asked. Never push to `main` directly; open a pull request. Commit
messages look like `fix(ui): use less memory and always end when closed`, with no
co-author lines.

## Reporting your work

Say what you ran and what you saw. Passing tests don't show that a window looks right, so
for visual work look at it, and say so if you couldn't. Say which systems you didn't check.

## Skills

Guides for common tasks are in `.claude/skills/`. Read the matching one before starting:

- `try-the-app`: open a build and look at a change
- `mouse-filter`: change how clicks are blocked, or look into a wrongly blocked click
- `release`: publish a new version
