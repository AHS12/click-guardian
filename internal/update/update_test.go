package update

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"runtime"
	"testing"

	"click-guardian/internal/config"
)

const content = "the new version"

// serve pretends to be GitHub, with one release.
func serve(t *testing.T, tag, digest string, names ...string) {
	config.Dir = t.TempDir()
	mux := http.NewServeMux()
	server := httptest.NewServer(mux)
	was := latest
	latest = server.URL + "/latest"
	t.Cleanup(func() { server.Close(); latest, config.Dir = was, "" })
	var assets []map[string]string
	for _, n := range names {
		assets = append(assets, map[string]string{"name": n, "browser_download_url": server.URL + "/file", "digest": digest})
	}
	mux.HandleFunc("/latest", func(w http.ResponseWriter, _ *http.Request) {
		json.NewEncoder(w).Encode(map[string]any{"tag_name": tag, "html_url": "https://example.test/page", "assets": assets})
	})
	mux.HandleFunc("/file", func(w http.ResponseWriter, _ *http.Request) { fmt.Fprint(w, content) })
}

// files are names of files for this system, as a release has them.
func files(version string) []string {
	switch runtime.GOOS {
	case "windows":
		return []string{fileName(version)}
	case "darwin":
		return []string{"click-guardian-" + version + "-mac-universal.dmg"}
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
		serve(t, c.tag, "", c.files...)
		r, err := Check(c.current)
		got := ""
		if r != nil {
			got = r.Version
		}
		if err != nil || got != c.want {
			t.Errorf("%s with %s released: got %q, %v; want %q", c.current, c.tag, got, err, c.want)
		}
	}
	serve(t, "nightly", "")
	if _, err := Check("2.0.0"); err == nil {
		t.Error("took a tag that is no version")
	}
}

func TestDownload(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("only opens the download page")
	}
	good := fmt.Sprintf("sha256:%x", sha256.Sum256([]byte(content)))
	bad := fmt.Sprintf("sha256:%x", sha256.Sum256([]byte("something else")))
	for _, c := range []struct {
		name, digest string
		ok           bool
	}{{"good", good, true}, {"changed", bad, false}, {"no fingerprint", "", false}} {
		serve(t, "v2.1.0", c.digest, files("2.1.0")...)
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
