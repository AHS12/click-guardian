---
name: mouse-filter
description: Change or debug how Click Guardian blocks clicks. Use for work in internal/hooks, for reports of clicks blocked wrongly or let through, and for drag fix, delay or protected button behaviour.
---

# Working on the mouse filter

A mistake here can leave someone unable to click, so make small changes and test each one.

## Where the rules are

| System | Hook | Rules |
|---|---|---|
| Windows | `hook_windows.go` | in the same file, from version 1 |
| macOS | `hook_darwin.go`, `hook_darwin.c` | `filter.go` |
| Linux | `hook_linux.go`, `ioctl_linux.go` | `filter.go` |

The scroll wheel has one rule for all three systems, in `wheel.go`.

All are in `internal/hooks`. The Windows rules differ from `filter.go` on purpose. Don't
merge them or copy a rule across unless the task asks for it, and say which systems a change
affects.

## What must stay true

- A press that is blocked has its release blocked too, and a press that is let through gets
  its release. Otherwise a button stays stuck down.
- Buttons that aren't protected pass untouched.
- The hook answers quickly. Windows drops a hook that is slow, so do no file access or
  waiting in it.
- When protection stops or the program ends, the mouse works normally again.

On Windows, the filter doesn't see clicks made while an administrator's window is in front.
So it may see a release without its press, and has to let it through. Blocking those caused
[AHS12/click-guardian#26](https://github.com/AHS12/click-guardian/issues/26).

## Test

1. Write the case first: in `filter_test.go` for macOS and Linux, or in
   `hook_windows_test.go` for Windows. Neither touches the real mouse.
2. Run `go test ./internal/hooks`.
3. On Linux, `sudo CLICK_GUARDIAN_UINPUT=1 go test ./internal/hooks` tests with a virtual
   mouse. It takes over the computer's own mice while it runs, so ask first. CI runs it on
   every pull request that changes code.
4. On Windows, setting `CLICK_GUARDIAN_REAL_MOUSE=1` also clicks with the real mouse, wherever
   the pointer is. Leave that to CI.
5. Try the change with the `try-the-app` skill, and ask the person to click, double-click and
   drag. Say plainly what nobody tried.
