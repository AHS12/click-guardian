# How the two programs run

The window (`click-guardian`) is a view of the background program
(`click-guardian-background`), which filters the mouse, shows the tray icon and keeps the
settings and the log. Closing the window ends it and frees its memory. Protection goes on.

- **One of each.** The background program holds a lock file, so a second one ends at once.
  Opening the window again brings the open one to the front.
- **Talking.** They exchange lines of JSON over a local socket in the user's cache folder
  (`internal/ipc`). Nothing listens on the network.
- **Different versions.** After an update, the window replaces an older background program.
- **On macOS** the background program is an app inside the app, and is opened as one. Started
  as the window's child, it would ask for the Accessibility permission in the window's name.

## Updating on macOS

The window downloads the new version, unpacks it beside the app and checks it. Then it starts
itself again as a helper without a window, and ends. The helper (`internal/update`):

1. waits for the window to end, has the background program quit, and holds its lock;
2. moves the old app aside and the new one into its place, and opens it;
3. waits until the new window says that it works. If it doesn't within a minute, the old app is
   put back and opened.

The steps of the last update are in `update.log` in the cache folder.

## Starting again after a crash

With "Start with Windows" on, the system looks after the background program:

| System | How | Back after |
|---|---|---|
| Windows | Scheduled task, at sign-in and every minute; does nothing while it runs | up to a minute |
| macOS | LaunchAgent | about 10 seconds |
| Linux | systemd user service | seconds |

It comes back protecting if it was protecting, with the same count. Choosing Quit is not a
crash: it stays closed until the next sign-in or until it is opened.

If the mouse filter stops answering, the background program notices within about ten seconds
and ends itself, so the system starts a fresh one. Reasons go to `crash.log` in the cache
folder.
