// Package updater checks GitHub releases and downloads new versions.
package updater

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

const (
	// The website endpoints are used instead of api.github.com, which allows
	// only 60 anonymous requests an hour per IP address.
	repoURL  = "https://github.com/Drexx-labs/volley"
	rawURL   = "https://raw.githubusercontent.com/Drexx-labs/volley"
	sumsName = "SHA256SUMS.txt"
)

type asset struct {
	Name string
	URL  string
}

type release struct {
	Tag    string
	Page   string
	Assets []asset
}

// Info is what the UI shows after a check.
type Info struct {
	Current   string `json:"current"`
	Latest    string `json:"latest"`
	Available bool   `json:"available"`
	Notes     string `json:"notes"`
	URL       string `json:"url"`
}

func get(ctx context.Context, url string) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "Volley-Updater")
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("cannot reach GitHub: %w", err)
	}
	if res.StatusCode != http.StatusOK {
		res.Body.Close()
		if res.StatusCode == http.StatusNotFound {
			return nil, errors.New("no published release found")
		}
		return nil, fmt.Errorf("GitHub replied %s", res.Status)
	}
	return res, nil
}

// latest reads the newest release tag from where /releases/latest redirects.
func latest(ctx context.Context) (release, error) {
	var r release
	req, err := http.NewRequestWithContext(ctx, http.MethodHead, repoURL+"/releases/latest", nil)
	if err != nil {
		return r, err
	}
	req.Header.Set("User-Agent", "Volley-Updater")
	client := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	}}
	res, err := client.Do(req)
	// A renamed or transferred repository answers with a redirect to its new
	// address first, so follow until a tag shows up.
	for hops := 0; err == nil && hops < 5 && res.StatusCode == http.StatusMovedPermanently; hops++ {
		res.Body.Close()
		next, locErr := res.Location()
		if locErr != nil || next.Scheme != "https" || next.Host != "github.com" {
			break
		}
		req.URL, req.Host = next, ""
		res, err = client.Do(req)
	}
	if err != nil {
		return r, fmt.Errorf("cannot reach GitHub: %w", err)
	}
	res.Body.Close()
	_, tag, ok := strings.Cut(res.Header.Get("Location"), "/releases/tag/")
	if !ok || tag == "" {
		if res.StatusCode >= http.StatusBadRequest {
			return r, fmt.Errorf("GitHub replied %s", res.Status)
		}
		return r, errors.New("no published release found")
	}
	r.Tag = tag
	r.Page = repoURL + "/releases/tag/" + tag
	version := strings.TrimPrefix(tag, "v")
	names := []string{sumsName}
	for _, goos := range []string{"windows", "darwin", "linux"} {
		names = append(names, "volley-"+version+suffix(goos))
	}
	for _, n := range names {
		r.Assets = append(r.Assets, asset{Name: n, URL: repoURL + "/releases/download/" + tag + "/" + n})
	}
	return r, nil
}

// notes returns the CHANGELOG.md section for the tag, or "" if unavailable.
func notes(ctx context.Context, tag string) string {
	res, err := get(ctx, rawURL+"/"+tag+"/CHANGELOG.md")
	if err != nil {
		return ""
	}
	defer res.Body.Close()
	data, err := io.ReadAll(io.LimitReader(res.Body, 1<<20))
	if err != nil {
		return ""
	}
	return Section(string(data), strings.TrimPrefix(tag, "v"))
}

// Section returns the CHANGELOG.md entry for a version, without its heading.
func Section(changelog, version string) string {
	var out []string
	found := false
	for _, line := range strings.Split(strings.ReplaceAll(changelog, "\r\n", "\n"), "\n") {
		if strings.HasPrefix(line, "## ") {
			found = strings.Contains(line, "["+version+"]")
			continue
		}
		if found {
			out = append(out, line)
		}
	}
	return strings.TrimSpace(strings.Join(out, "\n"))
}

// newer reports whether version a is higher than b (major.minor.patch).
func newer(a, b string) bool {
	parse := func(v string) (n [3]int, pre bool) {
		v, _, pre = strings.Cut(strings.TrimPrefix(v, "v"), "-")
		for i, p := range strings.SplitN(v, ".", 3) {
			n[i], _ = strconv.Atoi(p)
		}
		return n, pre
	}
	x, xPre := parse(a)
	y, yPre := parse(b)
	for i := range x {
		if x[i] != y[i] {
			return x[i] > y[i]
		}
	}
	return yPre && !xPre
}

// Check compares the running version with the latest release.
func Check(ctx context.Context, current string) (Info, error) {
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	r, err := latest(ctx)
	if err != nil {
		return Info{}, err
	}
	return Info{
		Current:   current,
		Latest:    strings.TrimPrefix(r.Tag, "v"),
		Available: newer(r.Tag, current),
		Notes:     notes(ctx, r.Tag),
		URL:       r.Page,
	}, nil
}

func suffix(goos string) string {
	switch goos {
	case "windows":
		return "-windows-amd64-setup.exe"
	case "darwin":
		return "-macos-universal.dmg"
	default:
		return "-linux-amd64.tar.gz"
	}
}

func checksum(sums, name string) string {
	for _, line := range strings.Split(sums, "\n") {
		if f := strings.Fields(line); len(f) == 2 && strings.TrimPrefix(f[1], "*") == name {
			return strings.ToLower(f[0])
		}
	}
	return ""
}

// Download fetches the latest package for goos and verifies its SHA-256.
func Download(ctx context.Context, current, goos string, progress func(done, total int64)) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Minute)
	defer cancel()
	r, err := latest(ctx)
	if err != nil {
		return "", err
	}
	if !newer(r.Tag, current) {
		return "", errors.New("you already have the latest version")
	}
	var pkg, sums asset
	for _, a := range r.Assets {
		if strings.HasSuffix(a.Name, suffix(goos)) {
			pkg = a
		}
		if a.Name == sumsName {
			sums = a
		}
	}
	if pkg.URL == "" || sums.URL == "" {
		return "", errors.New("this release has no verified download for your system")
	}
	res, err := get(ctx, sums.URL)
	if err != nil {
		return "", err
	}
	data, err := io.ReadAll(io.LimitReader(res.Body, 1<<20))
	res.Body.Close()
	if err != nil {
		return "", err
	}
	want := checksum(string(data), pkg.Name)

	dir, err := os.MkdirTemp("", "volley-update-*")
	if err != nil {
		return "", err
	}
	path := filepath.Join(dir, filepath.Base(pkg.Name))
	f, err := os.Create(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	res, err = get(ctx, pkg.URL)
	if err != nil {
		return "", err
	}
	defer res.Body.Close()
	h := sha256.New()
	if _, err := io.Copy(io.MultiWriter(f, h, &progressWriter{total: res.ContentLength, report: progress}), res.Body); err != nil {
		return "", err
	}
	if want == "" || hex.EncodeToString(h.Sum(nil)) != want {
		f.Close()
		os.RemoveAll(dir)
		return "", errors.New("checksum mismatch: download discarded")
	}
	return path, nil
}

// progressWriter reports download progress once per whole percent.
type progressWriter struct {
	done, total int64
	percent     int
	report      func(done, total int64)
}

func (w *progressWriter) Write(b []byte) (int, error) {
	w.done += int64(len(b))
	pct := 0
	if w.total > 0 {
		pct = int(w.done * 100 / w.total)
	}
	if w.total <= 0 || pct != w.percent {
		w.percent = pct
		w.report(w.done, w.total)
	}
	return len(b), nil
}
