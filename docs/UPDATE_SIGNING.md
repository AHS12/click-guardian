# The signature for updates

How the app knows that an update comes from the maintainer, and how to
set it up. It is free, and the same for Windows and macOS.

## How it works

There is a private key, which only the maintainer and the release workflow have, and a public
key, which is in the app. Each release gets a small list, `click-guardian-VERSION-update.txt`:

```
Click Guardian update 2.0.2
<SHA-256>  click-guardian-2.0.2-mac-universal.zip
<SHA-256>  click-guardian-2.0.2-windows-setup.exe
signature <made with the private key>
```

Before it installs anything, the app checks that one of its public keys fits the signature,
that the list is for the version it was offered, and that the file matches its SHA-256. If not,
it installs nothing and says so.

The release workflow signs with the private key from GitHub's secrets, so nobody has to do
anything for a release. Someone who can only replace a release's files can't make installed apps
accept them. Someone who takes over the GitHub account could, so turn on two-factor
authentication there.

| | This signature | [The certificate for macOS](MAC_SIGNING.md) |
|---|---|---|
| Checked by | The app, before it updates | macOS, and the app before it updates |
| For | Windows and macOS | macOS |
| Keeps the Accessibility permission | No | Yes |

It protects updates from the first version that has the public key, 2.0.2, and not the update
to it. Linux has no update from inside the app yet.

## Set it up, once

This makes the keys and the certificate for macOS, and gives them to GitHub. In PowerShell, from
the repository's folder:

```powershell
& "C:\Program Files\Git\bin\bash.exe" scripts/setup-signing.sh
```

Then commit `internal/update/keys.txt`, which has the public keys. A release without them, or
without the secret `UPDATE_SIGN_KEY`, stops before it builds.

The private files are in `click-guardian-signing` in your user folder. Keep a copy somewhere
safe, as GitHub can't give them back. Never put them in this repository, a chat or an email.
`update-key-spare.txt` is for when the first key is stolen.

## If a key is lost or stolen

- **Your copy is lost:** GitHub still signs releases. Only the copy is gone.
- **Stolen:** put the spare into the secret `UPDATE_SIGN_KEY`, and replace the stolen key's line
  in `internal/update/keys.txt` with a new key's. Apps that haven't updated yet still accept the
  stolen one.
- **Both lost, on GitHub too:** make new ones. Everyone has to download the next version by hand.
