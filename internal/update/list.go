package update

import (
	"bytes"
	"crypto/ed25519"
	_ "embed"
	"encoding/base64"
	"errors"
	"fmt"
	"runtime"
	"sort"
	"strings"
)

// Each release has a list with the fingerprints of the files that the app installs by
// itself, signed on the maintainer's computer. So a file that someone else puts on GitHub
// is not installed. cmd/sign-release makes the list; docs/UPDATE_SIGNING.md explains it.

//go:embed keys.txt
var keysFile string

// A variable for the tests.
var keys = Keys()

// ErrNotGenuine means that the new version may not come from the maintainer.
var ErrNotGenuine = errors.New("the update could not be verified")

const (
	title     = "Click Guardian update "
	signature = "signature "
)

var names = map[string]string{
	"windows": "click-guardian-%s-windows-setup.exe",
	"darwin":  "click-guardian-%s-mac-universal.zip",
}

// Files returns the names of the files that have to be in the list, for every system.
func Files(version string) (files []string) {
	for _, n := range names {
		files = append(files, fmt.Sprintf(n, version))
	}
	sort.Strings(files)
	return files
}

// fileName is the file for this system, or empty if the app can't install it by itself.
func fileName(version string) string {
	if n := names[runtime.GOOS]; n != "" {
		return fmt.Sprintf(n, version)
	}
	return ""
}

// ListName is the name of the signed list in a release.
func ListName(version string) string { return "click-guardian-" + version + "-update.txt" }

// Keys returns the public keys that this build accepts.
func Keys() (found []ed25519.PublicKey) {
	for _, line := range strings.Split(keysFile, "\n") {
		if k, err := base64.StdEncoding.DecodeString(strings.TrimSpace(line)); err == nil && len(k) == ed25519.PublicKeySize {
			found = append(found, k)
		}
	}
	return found
}

// SignList makes the list: the version, a line for each file with its SHA-256 in
// hexadecimal, and the signature of everything above it.
func SignList(version string, sums map[string]string, key ed25519.PrivateKey) []byte {
	var b bytes.Buffer
	fmt.Fprintf(&b, "%s%s\n", title, version)
	for _, name := range Files(version) {
		fmt.Fprintf(&b, "%s  %s\n", sums[name], name)
	}
	signed := ed25519.Sign(key, b.Bytes())
	fmt.Fprintf(&b, "%s%s\n", signature, base64.StdEncoding.EncodeToString(signed))
	return b.Bytes()
}

// ReadList returns the SHA-256 of each file, if one of the keys signed the list for
// exactly this version. Otherwise an older release could pass for a new one.
func ReadList(list []byte, version string, keys []ed25519.PublicKey) (map[string]string, error) {
	at := bytes.LastIndex(list, []byte("\n"+signature))
	if at < 0 {
		return nil, fmt.Errorf("%w: the list has no signature", ErrNotGenuine)
	}
	text, rest := list[:at+1], list[at+1+len(signature):]
	signed, err := base64.StdEncoding.DecodeString(strings.TrimSpace(string(rest)))
	if err != nil {
		return nil, fmt.Errorf("%w: the signature is damaged", ErrNotGenuine)
	}
	trusted := false
	for _, k := range keys {
		trusted = trusted || ed25519.Verify(k, text, signed)
	}
	if !trusted {
		return nil, fmt.Errorf("%w: the list is signed by someone else", ErrNotGenuine)
	}
	lines := strings.Split(strings.TrimSpace(string(text)), "\n")
	if lines[0] != title+version {
		return nil, fmt.Errorf("%w: the list is for another version", ErrNotGenuine)
	}
	sums := map[string]string{}
	for _, line := range lines[1:] {
		if sum, name, ok := strings.Cut(line, "  "); ok {
			sums[name] = sum
		}
	}
	return sums, nil
}
