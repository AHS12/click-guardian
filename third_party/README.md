# Changed copies of libraries

## systray

[fyne.io/systray](https://github.com/fyne-io/systray) at `af4e8e793ec4` (Apache License 2.0),
without its examples, and with two changes for Windows:

- `systray_windows.go` names its temporary icon file with `hash/fnv` instead of `crypto/md5`.
- `systray_notifier_unix.go` has the build tag that its other Unix files have, so D-Bus isn't
  built in on Windows.

Any use of Go's crypto packages builds in a 32 MB buffer (`crypto/internal/fips140/drbg`).
On Windows it was in use the first time a new version ran, so the background program took
36 MB instead of 3. A test in `cmd/click-guardian-background` checks that it stays out.
Once the library has both changes, remove this copy and the `replace` line in `go.mod`.
