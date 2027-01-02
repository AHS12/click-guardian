// Package update looks for a new version on GitHub and installs it. It is only for the
// window, and only goes online when the user asks: the background program must stay free
// of Go's network and crypto packages.
package update

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"

	"click-guardian/internal/ipc"
)

// latest leaves out drafts and pre-releases. A variable, so that a build for testing can
// look elsewhere.
var latest = "https://api.github.com/repos/AHS12/click-guardian/releases/latest"

// The limit is for the whole download, so one that hangs ends as well.
var client = &http.Client{Timeout: 10 * time.Minute}

// Release is a version newer than this one.
type Release struct {
	Version string
	Self    bool // this copy of the app can install it by itself

	file asset
	list asset  // the signed list, see ReadList
	path string // once downloaded
}

type asset struct {
	Name string `json:"name"`
	URL  string `json:"browser_download_url"`
}

// Check returns the newest release, or nil if the current version is up to date.
func Check(current string) (*Release, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	body, _, err := get(ctx, latest)
	if err != nil {
		return nil, err
	}
	defer body.Close()
	var answer struct {
		Tag    string  `json:"tag_name"`
		Assets []asset `json:"assets"`
	}
	if err := json.NewDecoder(body).Decode(&answer); err != nil {
		return nil, fmt.Errorf("could not read GitHub's answer: %w", err)
	}
	newest, err := parse(answer.Tag)
	if err != nil {
		return nil, err
	}
	running, err := parse(current)
	if err != nil {
		return nil, err
	}
	if !newest.after(running) {
		return nil, nil
	}

	r := &Release{Version: newest.String()}
	system := map[string]string{"windows": "-windows-", "darwin": "-mac-", "linux": "-linux-"}[runtime.GOOS]
	ready := false
	for _, a := range answer.Assets {
		ready = ready || strings.Contains(a.Name, system)
		switch a.Name {
		case fileName(r.Version):
			r.file = a
		case ListName(r.Version):
			r.list = a
		}
	}
	if !ready { // the files are added some minutes after a release is published
		return nil, nil
	}
	// The list is added by hand, so it may come later. Until then, people can still download.
	r.Self = r.file.URL != "" && r.list.URL != "" && canInstall()
	return r, nil
}

// Download fetches the new version and checks it against the fingerprint in the signed
// list. progress gets the part that has arrived, from 0 to 1.
func (r *Release) Download(progress func(float64)) error {
	want, err := r.fingerprint()
	if err != nil {
		return err
	}
	dir, err := folder()
	if err != nil {
		return err
	}
	Clean()
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	body, size, err := get(context.Background(), r.file.URL)
	if err != nil {
		return err
	}
	defer body.Close()

	path := filepath.Join(dir, fileName(r.Version))
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	hash := sha256.New()
	if _, err := io.Copy(io.MultiWriter(f, hash), &counter{r: body, size: size, report: progress}); err != nil {
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	if got := hex.EncodeToString(hash.Sum(nil)); !strings.EqualFold(got, want) {
		os.Remove(path)
		return fmt.Errorf("%w: the file does not match its fingerprint", ErrNotGenuine)
	}
	r.path = path
	return nil
}

// fingerprint returns the file's SHA-256 from the signed list.
func (r *Release) fingerprint() (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	body, _, err := get(ctx, r.list.URL)
	if err != nil {
		return "", err
	}
	defer body.Close()
	list, err := io.ReadAll(io.LimitReader(body, 64<<10))
	if err != nil {
		return "", err
	}
	sums, err := ReadList(list, r.Version, keys)
	if err != nil {
		return "", err
	}
	sum := sums[fileName(r.Version)]
	if sum == "" {
		return "", fmt.Errorf("%w: the list does not have the file", ErrNotGenuine)
	}
	return sum, nil
}

// Install replaces this app with the downloaded version, which then opens by itself. The
// caller has to end the program right after. protecting says whether protection is on, so
// that it comes back.
func (r *Release) Install(protecting bool) error {
	if r.path == "" {
		return errors.New("nothing has been downloaded")
	}
	return install(r, protecting)
}

// Clean removes what an earlier update left behind.
func Clean() {
	cleanInstall()
	cleanDownload()
}

func cleanDownload() {
	if dir, err := folder(); err == nil {
		os.RemoveAll(dir)
	}
}

func folder() (string, error) {
	dir, err := ipc.Dir()
	return filepath.Join(dir, "update"), err
}

func get(ctx context.Context, url string) (io.ReadCloser, int64, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, 0, err
	}
	request.Header.Set("User-Agent", "click-guardian")
	response, err := client.Do(request)
	if err != nil {
		return nil, 0, err
	}
	if response.StatusCode != http.StatusOK {
		response.Body.Close()
		return nil, 0, fmt.Errorf("GitHub answered %s", response.Status)
	}
	return response.Body, response.ContentLength, nil
}

// counter reports each percent once.
type counter struct {
	r          io.Reader
	size, read int64
	percent    int64
	report     func(float64)
}

func (c *counter) Read(b []byte) (int, error) {
	n, err := c.r.Read(b)
	c.read += int64(n)
	if c.size > 0 {
		if p := c.read * 100 / c.size; p > c.percent {
			c.percent = p
			c.report(float64(p) / 100)
		}
	}
	return n, err
}

type number [3]int

// parse reads "2.1.0", "v2.1.0" and "2.1.0-dev".
func parse(s string) (n number, err error) {
	text, _, _ := strings.Cut(strings.TrimPrefix(s, "v"), "-")
	parts := strings.Split(text, ".")
	if len(parts) != len(n) {
		return n, fmt.Errorf("%q is not a version", s)
	}
	for i, p := range parts {
		if n[i], err = strconv.Atoi(p); err != nil || n[i] < 0 {
			return n, fmt.Errorf("%q is not a version", s)
		}
	}
	return n, nil
}

func (n number) after(other number) bool {
	for i := range n {
		if n[i] != other[i] {
			return n[i] > other[i]
		}
	}
	return false
}

func (n number) String() string { return fmt.Sprintf("%d.%d.%d", n[0], n[1], n[2]) }
