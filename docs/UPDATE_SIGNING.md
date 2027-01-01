# The signature for updates

How the app knows that an update comes from the maintainer, how to make the keys, and how to
sign a release. It is free, and the same for Windows and macOS.

## How it works

There is a private key, which only the maintainer has, and a public key, which is in the app.
Each release gets a small list, `click-guardian-VERSION-update.txt`:

```
Click Guardian update 2.0.2
<SHA-256>  click-guardian-2.0.2-mac-universal.zip
<SHA-256>  click-guardian-2.0.2-windows-setup.exe
signature <made with the private key>
```

Before it installs anything, the app checks that one of its public keys fits the signature,
that the list is for the version it was offered, and that the file matches its SHA-256. If not,
it installs nothing and says so.

The private key isn't on GitHub. So someone who gets into the GitHub account can replace a file,
but can't make installed apps accept it. Turn on two-factor authentication there anyway: people
who download by hand get no such check.

| | This signature | [The certificate for macOS](MAC_SIGNING.md) |
|---|---|---|
| Checked by | The app, before it updates | macOS, and the app before it updates |
| For | Windows and macOS | macOS |
| Keeps the Accessibility permission | No | Yes |
| Kept in | The maintainer's computer | GitHub's secrets |

It protects updates from the first version that has the public key, 2.0.2, and not the update
to it. Linux has no update from inside the app yet.

## Make the keys, once

From the repository's folder:

```powershell
go run ./cmd/sign-release --new-keys
```

It puts two private keys into `click-guardian-signing` in your user folder, and the public ones
into `internal/update/keys.txt`. Commit that file: a release without it stops before it builds.

- `update-key.txt` signs every release.
- `update-key-spare.txt` is for when the first is lost or stolen. Keep it somewhere else, such
  as a USB stick, and not on the computer.

Back both up. Never put them in this repository, GitHub's secrets, a chat or an email.

## Sign a release

After the **Release** workflow has attached the files, from an up-to-date `main`:

```powershell
go run ./cmd/sign-release 2.0.2
```

It downloads the two files from the release, signs their fingerprints, and adds the list to the
release. It needs GitHub's `gh`, signed in.

It signs what is on GitHub at that moment, so run it soon after the workflow ends. Until then the
app shows the new version, but only offers the download page. If the workflow runs again for
Windows or macOS, sign again: the files are different ones.

## If a key is lost or stolen

- **Lost:** sign with the other one, by adding `--spare` before the version.
- **Stolen:** replace its line in `internal/update/keys.txt` with a new key's, and sign that
  release with the spare. Apps that haven't updated yet still accept the stolen key.
- **Both lost:** make new ones. Everyone has to download the next version by hand.
