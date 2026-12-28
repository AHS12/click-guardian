# Click Guardian v2: rewrite plan

Click Guardian v2 is a rewrite that ships on **Windows, macOS and Linux**. It moves from Fyne
to **Wails 3 + React + TypeScript**. It reuses the build, packaging, update and release
pipeline from [wails-desktop-template](https://github.com/AHS12/wails-desktop-template), but
not its look. The UI stays small and keeps Click Guardian's own identity (the counter circle
and shield), now with motion and more polish.

Status: draft, 2026-11-21.

> **Update, 2026-12-28: v2 stays on Fyne.** The first step is the UI only: Fyne 2.8.5, the
> same small window and look, now animated. The hook, the background process, macOS, Linux and
> distribution come later. The Wails sections and the memory table below are kept as research
> and are no longer the plan. The table used full working set, which overstates memory use.
>
> **Update, 2026-12-28: two programs.** The window and the background program are now
> separate ([how they run](SINGLE_INSTANCE.md)). Task Scheduler, launchd and systemd restart
> the background program; there is no guard of our own. On Linux it runs as the user, with a
> udev rule for access to the mouse, instead of the root helper described below. Packaging
> for all three systems follows the template ([release](RELEASE_BUILD.md)).

**Where the work happens:**
- **v2:** a fresh clone of `git@github.com:AHS12/click-guardian.git` in `K:\Projects\click-guardian`, on `v2/*` branches.
- **v1:** the old working folder (`go-double-click-fix`) stays exactly as it is, for going
  back to v1.
- **The `v1-final` tag** goes on the last v1 commit on `main`, before any v2 work is merged.

---

## 1. Why Wails, and the one rule that keeps it light

Both frameworks were measured on Windows 11 with an RTX 5060 Ti, using a minimal tray app in
each. The figure is working set summed over the app and all its child processes.

| State | Fyne 2.8.2 | Wails 3.1, window hidden | **Wails 3.1, window destroyed** |
|---|---|---|---|
| Window open | ~100 MB | ~400 MB | ~340 MB |
| **In tray** | ~100 MB (GL driver stays loaded) | ~410 MB (WebView2 still alive) | **~30 MB (1 process)** |
| Binary size | 23 MB | 12 MB | 12 MB |

Click Guardian spends almost all of its time in the tray, so Wails wins on the number that
matters, as long as this rule holds:

> **Rule 1: closing the window destroys it.** It never hides it. Set
> `DisableQuitOnLastWindowClosed: true`, call `window.Close()` on close and on minimise-to-tray,
> and create a new window when the tray asks for it. The template currently uses `Hide()`,
> so this is a deliberate departure from it.

Neither framework leaked memory over repeated open/close cycles. Reopening restarts WebView2,
which took about a second in the samples. macOS and Linux have not been measured yet (see
Phase 2).

Fyne's other strengths don't apply here:
- **Android** can't host this app at all, because Android apps can't intercept or drop global
  mouse clicks.
- **`fyne package`** doesn't produce a real installer.

---

## 2. Goals and non-goals

**Goals**
- **Don't break Windows.** The v1 Windows hook is battle-tested. v2 keeps its OS plumbing and
  every deliberate blocking rule, and changes only the bugs listed in §3.2 (see Rule 2).
- Release on Windows (x64 and arm64), macOS (universal) and Linux (deb, rpm, Arch and AppImage).
- macOS and Linux get the same protection Windows has: strict double-click blocking,
  per-button protection, drag fix, and adaptive delay. The high-privilege pause stays
  Windows-only.
- About 30 MB in the tray, and less than 1 ms of work per mouse event.
- A small, beautiful, animated window that is still recognisably Click Guardian.
- Real installers and auto-update. Builds are not code-signed for v2.0 (see §4.1).
- v1 users upgrade without losing their settings.

**Non-goals (for v2.0)**
- Android and iOS.
- Flatpak and Snap. Linux needs a privileged helper, which neither can install.
- Changing Windows blocking beyond the listed fixes.
- The template's notes example, documents, backups, S3 or keyring code, and its UI shell and
  styles.

---

## 3. Architecture: one interface, one shared set of rules, one adapter per OS

```
┌────────────────────────── Click Guardian (user process) ──────────────────────────┐
│  React UI (WebView, only while the window is open)                                  │
│        ▲ settings / stats (throttled events)                                        │
│  Go app: tray, settings, autostart, single instance, updater                        │
│        │  uses only  hooks.MouseHook                                                │
│  internal/hooks/                                                                    │
│    hook.go              interface + NewMouseHook()                                  │
│    rules/               shared decision logic (pure Go, all OSes)                   │
│    hook_windows.go      WH_MOUSE_LL plumbing from v1 → rules/                       │
│    hook_darwin.go       CGEventTap plumbing          → rules/                       │
│    hook_linux.go        client of the helper                                        │
│    hook_unsupported.go  any other OS                                                │
└────────────────────────────────────────────────────────────┬───────────────────────┘
                                                             │ Unix socket (Linux only)
                                     ┌───────────────────────▼────────────────────────┐
                                     │ cmd/click-guardian-helper (Linux, root)        │
                                     │ evdev grab → rules/ → uinput clone             │
                                     └────────────────────────────────────────────────┘
```

### 3.1 Rule 2: v1 is the reference, and only listed fixes may change behaviour

v2 fixes the v1 bugs on every OS from the start, Windows included. v1 stays available:
tag the last v1 commit `v1-final`, and `hook_windows.go` there is the reference.

- **Before anything moves, record what v1 does.** Phase 0 adds Windows-only
  characterisation tests in the *current* v1 repo. They feed recorded click traces into
  `LowLevelMouseProc` (with fake `MSLLHOOKSTRUCT`s) and save allow/block for each event.
  Traces cover:
  - good clicks
  - chatter
  - drags
  - drag bounce
  - long holds
  - side buttons
  - fast clicks shorter than 30 ms

  The saved results become `testdata/traces/*.json`.
- **`rules/` must reproduce every v1 result, except the fixes in §3.2.** Each trace where v2
  intentionally differs carries a note naming the fix (for example
  `"differs": "fix-adaptive-window"`). Any difference without a note fails the test.
- **The Windows OS plumbing is kept as it is:**
  - hook install and message loop
  - button decoding, including XBUTTON1/2
  - the high-privilege check and pause
  - the injected-event flag
  - `GetMouseButtons`

  Only the decision part of `LowLevelMouseProc` moves into `rules/`.
- The app's v1 type check (`app.hook.(*hooks.WindowsHook)` for `SetDragFix`) becomes an
  interface method, `SetDragFix(enabled, thresholdMs, pauseSec)`, on every OS.

### 3.2 `rules/`: one brain, with the v1 fixes

`internal/hooks/rules` is pure Go with no OS calls.
- **Input:** `Event{Button, Down/Up/Move, Time, Injected}`.
- **Output:** `Allow | Block(reason) | HoldUp(until)`.
- **State:** one mutex guards all of it.

**Kept from v1 exactly (deliberate design):**
1. **Sliding window.** A blocked press still restarts the delay, so a chatter burst stays
   blocked for as long as it lasts.
2. **Three checks on each press:**
   - a press within the delay of the previous press
   - a press while the button is still held
   - a press within the delay of the last completed click on the same button
3. **Stray releases are blocked.** This covers the release of a blocked press, and a release
   within the delay of the previous release.
4. **Drag fix.** A release is held for the threshold. If a press arrives first, both are
   dropped and the drag continues; otherwise the release is sent late. It covers left, right
   and middle.
5. **Adaptive delay** never goes below the user's setting, adds 25%, and is capped at 200 ms.
6. **Per-button protection,** with the default of left and right.

**Fixed in v2 (all OSes):**

| ID | v1 behaviour | v2 behaviour |
|---|---|---|
| `fix-adaptive-window` | After one click shorter than 30 ms, the delay goes up 25% and never comes back until protection restarts. The loop checks a lifetime count five times. | Keep the last 5 hold times per button. Raise the delay when 3 or more were under 30 ms; return to the user's setting when that's no longer true. Log both changes. |
| `fix-locking` | The drag-fix timer, the callback and the UI share maps, `blockedCount` and `pauseUntil` without the lock. | All state lives in `rules/` behind one mutex; the counter is atomic; the drag-fix timer goes through the same lock. |
| `fix-event-time` | Gaps are measured with `time.Now()` when the callback runs. A busy system squeezes two events together and can block a real click. | Use the event's own timestamp: `MSLLHOOKSTRUCT.Time` on Windows, `CGEventGetTimestamp` on macOS, the evdev timestamp on Linux. |
| `fix-unseen-press` | If protection starts while a button is held, the release is swallowed and the OS can think the button is still down. | A release is allowed through if `rules/` never saw its press. |
| `fix-sendinput` | The drag-fix release is sent with the deprecated `mouse_event`. | Windows uses `SendInput`; macOS uses `CGEventPost`; Linux writes to uinput. |

`fix-event-time` makes the same delay slightly *less* strict on a busy machine than v1 was,
and `fix-adaptive-window` removes the hidden extra 25% many v1 users had. Together, the same
setting can feel a little looser than in v1. The changelog says so, and the click-test pad
lets users check their delay. The v1 delay setting is kept as it is during migration, not
raised automatically.

### 3.3 The adapters

| | Windows | macOS | Linux |
|---|---|---|---|
| File | `hook_windows.go` (v1 plumbing + `rules/`) | `hook_darwin.go` (new, cgo) | `hook_linux.go` (new) + `cmd/click-guardian-helper` |
| Mechanism | `WH_MOUSE_LL` hook | `CGEventTap` on mouse down/up/drag events | the helper grabs the mouse (evdev) and passes events to a virtual copy (uinput), using [holoplot/go-evdev](https://github.com/holoplot/go-evdev) |
| Blocking | return 1 | return `NULL` from the tap | don't forward the event |
| Drag-fix release | `SendInput` | `CGEventPost` | write to the uinput device |
| Permissions | none (not admin) | Accessibility, plus Input Monitoring | root helper |
| OS-only feature | high-privilege pause (from v1) | — | — |
| Watch out for | Windows removes a hook that takes too long, so keep the callback tiny | The tap is turned off on timeout, so turn it back on when that happens; the permission is tied to the signature (§4.1) | hotplug, multi-interface receivers, hi-res wheel axes, never forwarding our own clone |

`hook_unsupported.go` changes only its build tag, to `!windows && !darwin && !linux`.

### 3.4 Linux helper
- `click-guardian-helper` is a separate small Go binary run by systemd as root, with
  hardening (`ProtectSystem`, `NoNewPrivileges` and similar).
- It finds pointer devices (those with `BTN_LEFT` and `EV_REL`), skips its own clones, grabs
  each mouse, and clones every capability, including `REL_WHEEL_HI_RES` and vendor/product
  IDs.
- **Fail open:** on any error it ungrabs everything, and a watchdog restarts it. A crash frees
  the mouse; a hang would not, so the event loop stays minimal.
- `hook_linux.go` is a thin client implementing `MouseHook`. It sends settings and
  pause/resume to `/run/click-guardian.sock` and receives stats and log lines. The helper
  checks the caller with `SO_PEERCRED` and accepts only the active session's user.
- On Linux the GUI needs no tray, because the helper keeps protecting with no window open.
  This also gets around GNOME's missing tray. A tray is optional where available.
- **How the helper is installed:**
  - **deb / rpm / Arch:** the package installs the helper, the systemd unit and the udev rule.
  - **AppImage:** a first-run "Set up protection" screen runs a one-time `pkexec` step. It
    copies the helper from the AppImage to `/usr/local/lib/click-guardian/` and installs
    the unit and udev rule.
    - The GUI and helper exchange versions over the socket. If an update brings a new
      helper, the app asks for the password once to replace it.
    - Settings has a **Remove helper** button, because deleting the AppImage alone would leave
      a root service holding the mouse.

### 3.5 The Go app
- **Tray:** menu (Open, Pause for 5 min, Protection on/off, Quit) and a tooltip showing the
  blocked count. The icon changes between the active and paused shield.
- **Window lifecycle:** follows Rule 1. The template already saves and restores window
  position.
- **Settings:** the same JSON fields as v1's `internal/config`, kept at
  `<UserConfigDir>/ClickGuardian/config.json`. v2 reads v1's file as it is and only adds
  new fields.
- **Autostart:**
  - Windows: Run key (v1's `pkg/platform`, kept)
  - macOS: `SMAppService` login item
  - Linux: XDG autostart for the GUI (the helper is always on through systemd)
- **Log:** `rules/` returns a short reason code with each decision and never formats strings
  in the callback. The adapter puts decisions into a non-blocking queue, as v1's log channel
  did, dropping entries when it's full. The app turns them into v1-style log lines and sends
  stats to the UI at most 10 times a second, only while the window exists.
- **Log:** a ring buffer in memory, about 500 entries. A "Save log" button is available for bug
  reports.

---

## 4. Taking the best of the template

**Take**
- Wails 3 project layout, `Taskfile.yml` and the `build/` folder.
- `appconfig/app.config.json` as the single source of the app name and ID, and `tools/appinfo`.
- Packaging:
  - Windows: NSIS installer (replaces WiX and `wix.json`)
  - macOS: `.app` + DMG + update zip
  - Linux: nfpm deb/rpm/Arch, and AppImage
- CI workflows (`ci`, `windows`, `macos`, `linux`, `release`), including the Linux test build
  that installs and starts each package.
- Updater (`update.go`, `update_windows.go`, `update_mac.go`, `update_appimage.go`), with the
  release file names kept in step with `release.yml`.
- Single instance, the second-launch handler, saving window position, and the quit guard
  pattern.
- Tooling: golangci-lint, ESLint, Vitest, the git hooks, and the `platform/shell.ts` approach
  with no generated bindings.

**Keep from v1**
- The Windows hook plumbing in `internal/hooks/hook_windows.go`, `internal/config`,
  `pkg/platform` (autostart), `internal/version`, and the shield icons.
- The last v1 commit, tagged `v1-final`, as the reference for behaviour and a fallback.

**Leave out**
- The notes example, documents, drafts, backup, export, secrets and S3 code.
- The template's UI shell, theme and styles.
- Close-to-tray using `Hide()`, which Rule 1 replaces.

**Installer upgrade path:** the NSIS installer finds a v1 MSI install and removes it first,
using v1's product/upgrade code from `templates/main.wxs`.

### 4.1 Signing: none for v2.0, same as the template

There are no certificates, so v2.0 follows the template's approach (`docs/releasing.md` there):

- **Windows:** unsigned installer and exe. SmartScreen warns on first launch; users choose
  **More info → Run anyway**. A self-signed Authenticode certificate wouldn't help, because
  SmartScreen doesn't trust it either.
- **macOS:** not notarised. Gatekeeper blocks the first launch; users allow it in **System
  Settings → Privacy & Security**.
  - **Click Guardian difference:** macOS ties the Accessibility permission to the app's
    signature. The template's ad-hoc signature changes with every build, so after each
    update users would have to grant Accessibility again (remove the app from the list
    and add it back).
  - **To avoid this, sign with a stable self-signed certificate:** make one code-signing
    certificate once, store it as a CI secret, and sign every release with it. Gatekeeper
    still warns on first install, but the permission should survive updates.
  - Phase 4 checks this on a real update before it's relied on. If it doesn't hold, the
    updater shows a "grant Accessibility again" step after each update.
- **Linux:** packages unsigned (as in the template). The AppImage `pkexec` step is the only
  password prompt.
- **Later:** the Click Guardian website gets an install page for each OS, with screenshots of
  the SmartScreen and Gatekeeper steps and the macOS permission step. The README and the
  app's first-run screens link to it. The template's `sign` tasks stay in the Taskfiles, so
  real signing can be switched on later without other changes.

---

## 5. Look and feel

The look builds on v1 rather than starting over. The window is small (about 340×520) and
built around one large animated element.

- **Hero: the protection ring.** v1's green circle becomes a ring with the shield inside.
  - It breathes slowly while protection is on and turns grey when paused.
  - Each blocked click sends a ripple outward from the ring and ticks the counter up,
    rolling the digits.
  - The counter text scales down automatically for large numbers, fixing roadmap issue #6.
- **Start/Stop** is one pill button that changes colour and label as the ring switches state.
- **Delay control:** a slider with a live **click-test pad**. Double-click the pad to see
  whether the current delay would block it, along with the measured gap in ms.
- **Activity feed** replaces the raw log. It shows short entries with an icon that animate in,
  are grouped when there's a burst, and can be expanded to the full v1 log line.
- **Settings** slide in as a panel within the same window rather than opening a dialog:
  - buttons to protect
  - drag fix
  - pause time
  - start at login
  - close behaviour
- **First run on macOS:** an animated step-by-step for the Accessibility permission, which
  detects when the permission is granted.
- **First run on Linux:** a page that checks the helper is running. On AppImage it offers the
  `pkexec` setup.
- **Motion rules:**
  - CSS transitions with the Motion library for React (exact version pinned).
  - Every animation honours `prefers-reduced-motion`.
  - Animations exist only while the window is open, so they cost nothing in the tray.
- **Theme:** dark by default with a light option, using its own colour tokens.

---

## 6. Phases

Each phase ends with something that can be shown and is checked on real hardware.

| # | Phase | Done when |
|---|---|---|
| 0 | **Record v1:** tag `v1-final` on `main`; characterisation tests for the v1 `hook_windows.go`, saved as `testdata/traces/` | Tests pass on the Windows CI runner against unchanged v1 code |
| 1 | **`rules/` + Windows on it:** `rules/` with the six kept behaviours and five fixes; `hook_windows.go` keeps its plumbing and calls `rules/`; a Wails 3 project on `v2/*` branches with template pieces copied in and the example removed; a minimal UI drives the hook | Every trace matches v1, or differs only where a named fix says so; `go test -race` is clean; the callback is benchmarked well under 1 ms; a v1 user's config loads; on a real faulty mouse, v2 blocks everything v1 blocked except where a listed fix applies |
| 2 | **Lifecycle and measurements:** Rule 1, tray, settings, autostart; RAM measured on all 3 OSes | RAM in the tray is recorded for all 3 OSes in this document |
| 3 | **UI:** ring, counter, delay and test pad, activity feed, settings panel, animations | Reviewed on screen at 100%/150% scaling, in light and dark, with reduced motion on and off |
| 4 | **macOS adapter:** `hook_darwin.go` on `rules/`, permission flow, self-signed certificate in CI | The same traces pass through the macOS event conversion; Accessibility permission survives an update from one release build to the next; drag fix works in Finder |
| 5 | **Linux:** helper, `hook_linux.go`, systemd unit, socket, deb/rpm/Arch, then AppImage with the `pkexec` setup | Works on GNOME Wayland, KDE Wayland and an X11 session; hotplug works; killing the helper gives the mouse back; Remove helper leaves nothing behind |
| 6 | **Release:** updater, NSIS upgrade from v1 MSI, README with first-launch steps for unsigned builds, user guide, screenshots | v1 → v2 upgrade keeps settings on Windows; release workflow publishes all assets; a fresh install on each OS works by following only the README |

If Linux runs late, Phases 0–4 and 6 can ship as v2.0 for Windows and macOS, with Linux following
in v2.1. Nothing on Windows waits for it.

---

## 7. Risks

| Risk | Plan |
|---|---|
| Moving the decisions into `rules/` changes Windows blocking without anyone noticing | Rule 2: v1's recorded traces run in CI and only named fixes may differ; side-by-side test with v1 on a real faulty mouse; `v1-final` stays available to compare against or ship from |
| A fix makes blocking feel looser to v1 users | Changelog explains `fix-adaptive-window` and `fix-event-time`; the click-test pad shows what the delay does; users can raise the delay |
| The new code slows the Windows hook | `rules/` does no logging, string formatting or allocation; the adapter's queue never blocks; the callback is benchmarked |
| macOS turns the event tap off | Watch for the disabled event and re-enable it; a self-test in the tray shows a warning if blocking stops |
| macOS or Linux behaves differently from Windows | All three adapters run the same `rules/` and the same traces |
| Linux helper hangs while it has the mouse grabbed | Minimal event loop, systemd watchdog, ungrab on any error |
| AppImage user deletes the file and leaves the helper behind | Remove helper button in settings; the helper also stops itself if no GUI has connected for 30 days |
| WebView2 missing on old Windows 10 | The NSIS installer includes the WebView2 bootstrapper (template already does this) |
| Users confused by the macOS permission prompt | Guided first-run flow and a test pad that proves it works |
| Unsigned builds scare users off, or antivirus flags the Windows hook | Clear first-launch steps in the README, and later on the website; publish SHA-256 checksums with each release; report false positives to the antivirus vendors |
| macOS asks for Accessibility again after every update | Stable self-signed certificate (§4.1); if that fails, an in-app step to grant it again |

---

## 8. Later (not v2.0)

- Roadmap #11 (a faulty right-click acting as a hold) and #13 (scroll wheel correction).
- Per-app exclusions, such as turning protection off in games.
- A website with install guides for each OS.
- Real code signing (Windows certificate, Apple Developer ID with notarisation) once
  available.

---

## 9. Open questions

None right now.

## 10. Decisions

| Date | Decision |
|---|---|
| 2026-11-21 | Wails 3 over Fyne and egui; the window is destroyed on close (Rule 1) |
| 2026-11-21 | Linux ships with a root helper; AppImage included with a one-time `pkexec` setup |
| 2026-11-21 | One `rules/` package on all three OSes. v2 fixes v1's bugs from the start (§3.2), Windows included. v1 stays as `v1-final` for reference |
| 2026-11-21 | v2 is built in a fresh clone of `AHS12/click-guardian` (`K:\Projects\click-guardian`); the old `go-double-click-fix` folder stays as it is |
| 2026-11-21 | No code signing for v2.0, as in the template. macOS uses a stable self-signed certificate so Accessibility survives updates; a website with install guides comes later |
