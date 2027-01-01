---
name: release
description: Publish a new version of Click Guardian. Use only when the user asks to bump the version or make a release.
disable-model-invocation: true
---

# Releasing a version

Ask before each push, merge and publish.
[docs/RELEASE_BUILD.md](../../../docs/RELEASE_BUILD.md) has the list of files a release makes.

1. **Version.** Set `VERSION` in `build/build.conf`.
2. **Changelog.** Add the version to the top of `CHANGELOG.md`, as `## 2.1.0` and a list of
   what people will notice, in plain words. Read the commits since the last tag, and check
   each claim against the code. Then run `bash scripts/check-version.sh`.
3. **Screenshots.** If the window changed, replace `image.png`, `image1.png` and `image2.png`, which the
   README shows.
4. **Check.** Run `make test`, and `make release` for this system's installers.
5. **Pull request.** Open one into `main`. CI builds every package, installs it on a clean
   system and starts the app. Look at the screenshots in the run's artifacts: a green run
   doesn't show that the window looks right.
6. **Publish.** After the merge, publish a GitHub release on `main` with the tag `vVERSION`.
   The **Release** workflow stops if the tag and the version differ.
7. **Sign.** When the files are attached, ask the user to run `go run ./cmd/sign-release VERSION`
   in the repository. Don't run it or read the keys yourself. Without it, the app can't update
   itself to this version. See [docs/UPDATE_SIGNING.md](../../../docs/UPDATE_SIGNING.md).
8. **Afterwards.** Check that every file in `docs/RELEASE_BUILD.md` is attached. If one
   system failed, fix it and run the workflow again from Actions with the tag and that system.
   It builds the tag, so a fix in the code needs a new version. Then step 7 again.

The files aren't signed, and nobody can test real clicks on macOS in CI. Say so in the
release notes until that changes.
