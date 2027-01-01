# The signing certificate for macOS

Why Mac releases are signed with a certificate of our own, how to make it, and where it is
kept. It is free and doesn't need a Mac.

## The problem

Up to 2.0.1, releases were signed without a certificate ("ad hoc"). macOS remembers the
Accessibility permission together with a rule for what counts as the same app. Without a
certificate, that rule is the fingerprint of one exact build. After an update the app no longer
meets it, although System Settings still shows it as allowed
([issue 32](https://github.com/AHS12/click-guardian/issues/32)).

With a certificate the rule is the app's identifier and the certificate. Both stay the same in
every version.

| | No certificate | Our own | Apple's, $99 a year |
|---|---|---|---|
| The permission stays after an update | No | Yes | Yes |
| Opens without "Open Anyway" the first time | No | No | Yes, if Apple has checked the app too |

## Does it work?

- **Apple** describes the rule in
  [TN3127](https://developer.apple.com/documentation/technotes/tn3127-inside-code-signing-requirements):
  macOS checks that a new version meets the rule of the version that got the permission, and
  without a certificate the rule is tied to that one version.
- **[Vesper](https://github.com/rahulsharmavishwakarma/vesper/issues/371)** did the same. Its
  owner confirmed on a Mac that updates no longer ask for Accessibility. An earlier try still
  asked, perhaps because the version before it had no certificate yet.
- **[EcoPaste](https://github.com/ayangweb/EcoPaste/pull/1587)** has signed its releases this
  way since 2.4.2, and [Klip](https://github.com/thrxpt/Klip/pull/9),
  [PulseScribe](https://github.com/KLIEBHAN/pulsescribe/pull/105),
  [Picora](https://github.com/Party4Bread/Picora/pull/34) and
  [ShoreShot](https://github.com/nguucode/shoreshot/pull/8) made the same change for the same
  problem. They describe the method, not a test on a Mac over two updates.

CI checks that a second version meets the first one's rule. Whether the permission really stays
can only be seen on a Mac: see "Test it" below.

## Make it, once

In PowerShell on Windows, with Git installed:

```powershell
& "C:\Program Files\Git\bin\bash.exe" -lc 'mkdir -p ~/click-guardian-signing && cd ~/click-guardian-signing && bash /k/Projects/click-guardian/build/darwin/make-certificate.sh'
```

On a Mac or Linux, run `build/darwin/make-certificate.sh` from an empty folder outside this
repository. It makes three files, and doesn't replace existing ones.

Then give the certificate and its password to GitHub:

```powershell
& "C:\Program Files\Git\bin\bash.exe" -lc 'gh secret set MAC_SIGN_P12 --repo AHS12/click-guardian < ~/click-guardian-signing/click-guardian-sign.p12.base64.txt'
```

```powershell
& "C:\Program Files\Git\bin\bash.exe" -lc 'gh secret set MAC_SIGN_PASSWORD --repo AHS12/click-guardian < ~/click-guardian-signing/click-guardian-sign.password.txt'
```

`gh secret list --repo AHS12/click-guardian` shows that both are there, but not what they hold.

## Where it is kept

- **GitHub's secrets**, for the release build. Nobody can read them there again, but anyone who
  can change this repository's workflows could use them. Pull request builds don't get them, and
  are signed without a certificate.
- **A backup of the three files**, in a password manager or on a USB stick. GitHub can't give
  them back.
- **Never** in this repository, a chat or an email.

If it is **lost**, make a new one. Everyone on a Mac then has to download that version by hand
and allow the app again. If it is **stolen**, someone could make an app that macOS takes for
Click Guardian, with its permission. Replace it then too.

It is valid for 20 years.

## Test it

1. Make two builds with different versions, both signed with the certificate.
2. Install the first one on a Mac, allow it under Accessibility, and start protection.
3. Update to the second one. Protection has to start without macOS asking again.

The first version with the certificate asks once more, because the one before had none. So the
test has to go from one signed version to another.
