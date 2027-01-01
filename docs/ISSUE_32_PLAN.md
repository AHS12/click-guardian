# Plan for issue 32: protection stops after an update on a Mac

[Issue 32](https://github.com/AHS12/click-guardian/issues/32). Written 1 January 2027.
Planned for version 2.0.2, which the website's page already names.

## What goes wrong

1. **The permission is lost with each update.** Releases are signed without a certificate, so
   macOS sees every build as a different app. The old entry under Accessibility stays in the
   list, switched on, but no longer counts. Turning it off and on doesn't renew it.
   Seen on a Mac with 2.0.1: after removing the entry and allowing the app again, protection
   started.
2. **The message names the wrong app.** It says "Click Guardian Background", while macOS lists
   "Click Guardian.app". Most likely this is because the window starts the background program
   as its child, so macOS asks in the window's name.
3. **Updating is done by hand.** Only the Windows setup updates itself. Everywhere else the
   button opens GitHub.

An updater alone would cause problem 1 on every update, so the two ship together.

## Step 1: help people now (website)

- [x] A page with the workaround: `/docs/help/mac-after-update/`
- [x] Correct the name on the install, troubleshooting and update pages
- [x] Azizul looks at the page
- [x] Publish the site, then check the page online
- [x] Comment on the issue with the link

## Step 2: keep the permission

Written, but not run on a Mac yet. The certificate itself still has to be made.

- [x] Start the background program as an app of its own (`internal/supervise`), so macOS
      always uses the one name, whether the window or the system starts it.
- [x] When someone presses Start and the permission is missing, clear the old entries of both
      names with `tccutil`, then ask again. Only then: never at sign-in, and never for a build
      with `--data-dir`, which would clear the installed app's permission.
- [x] Sign every release with the same self-signed certificate (`build/darwin/package.sh`), as
      `V2_PLAN.md` decided. Azizul creates it once with a script and adds it to GitHub's
      secrets. Keep a backup: a new certificate means everyone has to allow the app again.
- [x] CI checks that a second build meets the first one's signing requirement.

Everyone on a Mac has to allow the app once more after this release.

## Step 3: updates on macOS

Written, but not run on a Mac yet.

Modelled on the updater of easy-props and Wails v3, but with a helper of our own: this app uses
Fyne, and has two programs that must both close first.

- [x] Attach `click-guardian-VERSION-mac-universal.zip` to releases, beside the disk image.
- [x] Download, check the SHA-256 from the signed list, and unpack beside the installed app, refusing
      links and paths that lead outside. Check the signature, and that both programs start and
      report the new version.
- [x] The helper waits for the window to end, asks the background program to quit, and holds
      its lock so that no other starts. Then it swaps the app and keeps the old one.
- [x] The new window turns protection back on and reports that it works. Without that report,
      the helper puts the old version back and opens it.
- [x] Each update writes its steps to `update.log`.
- [x] No Update Now for a copy that can't replace itself: run from the disk image, from
      macOS's temporary copy, or from a folder that can't be written to.
- [x] Otherwise, and on Linux, the button opens the website's download page, at the right system.

- [x] Updates on Windows and macOS need a list signed with a key that isn't on GitHub. See
      [UPDATE_SIGNING.md](UPDATE_SIGNING.md). Azizul makes the keys.

Apart from that signature, Windows keeps its updater as it is. Updating the Linux AppImage from inside the app is for a
later version.

## Step 4: check and release

- [x] Tests for the swap, including each way it can fail.
- [ ] CI runs a real update of the Mac app, and one that has to be undone.
- [ ] On a real Mac: two signed builds, updating from one to the other, with the permission
      still there. CI can't show this, and the release waits for it.
- [ ] Update the changelog, the user guide and the website page, and close the issue.

## Not certain yet

- Whether the permission survives an update with a self-signed certificate. If it doesn't, the
  clearing in step 2 still makes it one switch instead of the whole workaround.
- Whether `tccutil` can clear the entries without an administrator, and on a Mac managed by a
  company, like the one this was seen on.
- Whether macOS lets the app replace itself in Applications without asking.
