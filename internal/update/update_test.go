package update

import (
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"runtime"
	"strings"
	"testing"

	"click-guardian/internal/config"
)

const content = "the new version"

// serve pretends to be GitHub, with one release and its signed list, if any.
func serve(t *testing.T, tag string, list []byte, names ...string) {
	config.Dir = t.TempDir()
	mux := http.NewServeMux()
	server := httptest.NewServer(mux)
	was := latest
	latest = server.URL + "/latest"
	t.Cleanup(func() { server.Close(); latest, config.Dir = was, "" })
	var assets []map[string]string
	for _, n := range names {
		assets = append(assets, map[string]string{"name": n, "browser_download_url": server.URL + "/file"})
	}
	if list != nil {
		name := ListName(strings.TrimPrefix(tag, "v"))
		assets = append(assets, map[string]string{"name": name, "browser_download_url": server.URL + "/list"})
	}
	mux.HandleFunc("/latest", func(w http.ResponseWriter, _ *http.Request) {
		json.NewEncoder(w).Encode(map[string]any{"tag_name": tag, "assets": assets})
	})
	mux.HandleFunc("/file", func(w http.ResponseWriter, _ *http.Request) { fmt.Fprint(w, content) })
	mux.HandleFunc("/list", func(w http.ResponseWriter, _ *http.Request) { w.Write(list) })
}

// files are names of files for this system, as a release has them.
func files(version string) []string {
	switch runtime.GOOS {
	case "windows":
		return []string{fileName(version)}
	case "darwin":
		return []string{"click-guardian-" + version + "-mac-universal.dmg", fileName(version)}
	}
	return []string{"click-guardian-" + version + "-linux-amd64.deb"}
}

func TestCheck(t *testing.T) {
	for _, c := range []struct {
		current, tag string
		files        []string
		want         string
	}{
		{"2.0.0", "v2.0.1", files("2.0.1"), "2.0.1"},
		{"2.9.0", "v2.10.0", files("2.10.0"), "2.10.0"},
		{"2.0.0", "v2.0.0", files("2.0.0"), ""},
		{"2.0.0", "1.0.5", files("1.0.5"), ""},
		{"2.0.0-dev", "v2.1.0", files("2.1.0"), "2.1.0"},
		{"2.0.0", "v2.1.0", nil, ""}, // published, but its files aren't there yet
		{"2.0.0", "v2.1.0", []string{"click-guardian-2.1.0-other-system.bin"}, ""},
	} {
		serve(t, c.tag, nil, c.files...)
		r, err := Check(c.current)
		got := ""
		if r != nil {
			got = r.Version
		}
		if err != nil || got != c.want {
			t.Errorf("%s with %s released: got %q, %v; want %q", c.current, c.tag, got, err, c.want)
		}
	}
	serve(t, "nightly", nil)
	if _, err := Check("2.0.0"); err == nil {
		t.Error("took a tag that is no version")
	}
}

func TestDownload(t *testing.T) {
	if runtime.GOOS == "linux" {
		t.Skip("only opens the download page")
	}
	ours, spare, other := newKey(t), newKey(t), newKey(t)
	was := keys
	keys = []ed25519.PublicKey{ours.Public().(ed25519.PublicKey), spare.Public().(ed25519.PublicKey)}
	t.Cleanup(func() { keys = was })
	list := func(version, content string, key ed25519.PrivateKey) []byte {
		sums := map[string]string{}
		for _, f := range Files(version) {
			sums[f] = fmt.Sprintf("%x", sha256.Sum256([]byte(content)))
		}
		return SignList(version, sums, key)
	}
	good := list("2.1.0", content, ours)
	changed := strings.Replace(string(list("2.1.0", "something else", ours)),
		fmt.Sprintf("%x", sha256.Sum256([]byte("something else"))), fmt.Sprintf("%x", sha256.Sum256([]byte(content))), -1)
	unsigned, _, _ := strings.Cut(string(good), signature)
	for _, c := range []struct {
		name string
		list []byte
		ok   bool
	}{
		{"good", good, true},
		{"spare key", list("2.1.0", content, spare), true},
		{"other file", list("2.1.0", "something else", ours), false},
		{"someone else's key", list("2.1.0", content, other), false},
		{"changed after signing", []byte(changed), false},
		{"added after signing", append([]byte("first\n"), good...), false},
		{"list of an older version", list("2.0.0", content, ours), false},
		{"no signature", []byte(unsigned), false},
		{"empty", []byte{}, false},
	} {
		serve(t, "v2.1.0", c.list, files("2.1.0")...)
		r, err := Check("2.0.0")
		if err != nil {
			t.Fatal(err)
		}
		if r.Self {
			t.Error("a test program is not an installed app")
		}
		done := 0.0
		err = r.Download(func(p float64) { done = p })
		if (err == nil) != c.ok {
			t.Errorf("%s: %v", c.name, err)
		}
		if !c.ok {
			if !errors.Is(err, ErrNotGenuine) {
				t.Errorf("%s: %v does not say that it isn't genuine", c.name, err)
			}
			if r.Install(false) == nil {
				t.Errorf("%s: would install it", c.name)
			}
			continue
		}
		if b, _ := os.ReadFile(r.path); string(b) != content || done != 1 {
			t.Errorf("got %q, progress %v", b, done)
		}
		Clean()
		if _, err := os.Stat(r.path); err == nil {
			t.Error("the download is still there")
		}
	}
}

func newKey(t *testing.T) ed25519.PrivateKey {
	_, key, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	return key
}
