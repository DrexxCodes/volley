// Package updater checks GitHub releases and downloads new versions.
package updater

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
	"strconv"
	"strings"
	"time"
)

const (
	latestURL = "https://api.github.com/repos/DrexxCodes/volley/releases/latest"
	sumsName  = "SHA256SUMS.txt"
)

type asset struct {
	Name string `json:"name"`
	URL  string `json:"browser_download_url"`
}

type release struct {
	Tag    string  `json:"tag_name"`
	Notes  string  `json:"body"`
	Page   string  `json:"html_url"`
	Assets []asset `json:"assets"`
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

func latest(ctx context.Context) (release, error) {
	var r release
	res, err := get(ctx, latestURL)
	if err != nil {
		return r, err
	}
	defer res.Body.Close()
	return r, json.NewDecoder(res.Body).Decode(&r)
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
		Notes:     r.Notes,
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
