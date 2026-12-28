---
name: try-the-app
description: Build and open Click Guardian and check a change by looking at it. Use after any change to the window, tray or settings, or when asked to run or screenshot the app.
---

# Trying a change in the app

## Open it

`make dev` builds the app and opens it apart from an installed copy.

To take a screenshot on Windows, start the window yourself, so you know its process. In
PowerShell, from the repository root:

```powershell
make build
$data = "$pwd\dist\dev\data"
$app = Start-Process dist\dev\click-guardian.exe -ArgumentList '--data-dir', "`"$data`"" -PassThru
Start-Sleep 3
python .claude\skills\try-the-app\screenshot.py $app.Id dist\dev\window.png
```

The script needs Python with Pillow. It captures only the app's own window, even when others
cover it. Add `'--auto-protect'` to the arguments to start with protection on. That filters
the real mouse of this computer, so ask first if someone is using it.

## Close it

```powershell
dist\dev\click-guardian-background.exe --close --data-dir "$pwd\dist\dev\data"
```

This ends the window and the background program of this build. Never end processes by the
name `click-guardian`: the installed app has the same name.

## What to check

- The thing you changed, by using it.
- Starting and stopping protection, and opening Settings and About, after any change to
  the window.
- Memory, after a change to drawing or animation: open and close pages many times and see
  that it levels off.
- `crash.log` in the data folder.

On macOS, the app has to be allowed under Accessibility before it can filter clicks, and only
a person can do that. For systems you don't have, a pull request's CI run keeps screenshots
of the app as artifacts.

Say what you saw, and what you didn't get to.
