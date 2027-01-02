# Changelog

What's new in each version.

## 2.0.2

- On a Mac, the app now updates itself: open About, press Check for Updates, then Update Now.
  If the new version doesn't work, the old one comes back.
- On a Mac, updates should no longer make you allow the app under Accessibility again
  ([issue 32](https://github.com/AHS12/click-guardian/issues/32)). Install this version by
  hand, and allow it one last time.
- On a Mac, if the permission is missing, pressing Start clears the old entry and asks again.
- On Windows and macOS, the app checks that an update really comes from Click Guardian before it
  installs it.
- Where the app can't update itself, the button now opens the download page on the website.

## 2.0.1

- On Linux, protection now starts after you enter your password. Before, the app could ask
  for it again and again without ever starting
  ([issue 29](https://github.com/AHS12/click-guardian/issues/29)).
- While the app waits for permission on Linux and macOS, it says "Needs permission" instead
  of "Failed to start".
- On Linux, the log says so when no mouse was found, and gives the reason if protection
  can't start.

## 2.0.0 (29 December 2026)

- Now for Windows, macOS and Linux.
- A new window: a new look, smooth animations, and Settings and About as pages of their own.
- Much less memory while it stays in the tray: about 4 MB, as the window ends when you close it.
- Protection comes back by itself if the app crashes, when "Start with Windows" is on.
- Start and stop protection from the tray menu.
- On Windows, clicking between windows no longer sometimes needs a second click
  ([issue 26](https://github.com/AHS12/click-guardian/issues/26)).
- For worn scroll wheels: Settings can block jumps in the wrong direction while you scroll
  ([issue 24](https://github.com/AHS12/click-guardian/issues/24)).
- A setup program for Windows that needs no administrator, beside the MSI and the zip.
- Check for updates from the About page. The setup program's copy updates itself with one
  click; others open the download page. The app never goes online unless you press it.
- A clearer icon in the menu bar on macOS and in the tray on Linux.

## 1.0.5 (10 January 2026)

- Drag fix, a new setting for mice that drop things while you drag them ([issue 15](https://github.com/AHS12/click-guardian/issues/15)).
- Protection pauses while you use a window that runs as administrator, so drags don't get
  stuck ([issue 18](https://github.com/AHS12/click-guardian/issues/18)).
- A new Settings window.

## 1.0.4 (18 August 2025)

- Protect any mouse button, including the middle and side ones.
- The mouse filter was rewritten.
- Only one copy of the app runs at a time.

## 1.0.3 (1 July 2025)

- An MSI installer for Windows.

## 1.0.0 (29 June 2025)

- The first version, for Windows: blocks accidental double clicks, with a delay you choose, a
  log of clicks, a tray icon and "Start with Windows".

The files of every version are in the
[releases on GitHub](https://github.com/AHS12/click-guardian/releases).
