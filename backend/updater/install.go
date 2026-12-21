package updater

import (
	"archive/tar"
	"compress/gzip"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// Launch installs the downloaded package and restarts Volley. It reports
// whether the running app should now quit.
func Launch(path, goos string) (bool, error) {
	if goos == "windows" {
		// The installer replaces the files and relaunches Volley.
		return true, exec.Command(path, "/SILENT", "/CLOSEAPPLICATIONS").Start()
	}
	exe, err := os.Executable()
	if err == nil {
		exe, err = filepath.EvalSymlinks(exe)
	}
	if err != nil {
		return false, err
	}
	if goos == "darwin" {
		return installMac(path, exe)
	}
	if err := replaceBinary(path, exe); err != nil {
		return false, fmt.Errorf("cannot install (download kept at %s): %w", path, err)
	}
	return true, exec.Command(exe).Start()
}

// replaceBinary extracts "volley" from the archive and renames it over exe.
func replaceBinary(archive, exe string) error {
	f, err := os.Open(archive)
	if err != nil {
		return err
	}
	defer f.Close()
	gz, err := gzip.NewReader(f)
	if err != nil {
		return err
	}
	tr := tar.NewReader(gz)
	for {
		h, err := tr.Next()
		if errors.Is(err, io.EOF) {
			return errors.New("the archive does not contain volley")
		}
		if err != nil {
			return err
		}
		if h.Typeflag != tar.TypeReg || filepath.Base(h.Name) != "volley" {
			continue
		}
		tmp, err := os.CreateTemp(filepath.Dir(exe), ".volley-new-*")
		if err != nil {
			return err
		}
		defer os.Remove(tmp.Name()) // no-op after a successful rename
		_, err = io.Copy(tmp, tr)
		if cerr := tmp.Close(); err == nil {
			err = cerr
		}
		if err != nil {
			return err
		}
		if err := os.Chmod(tmp.Name(), 0o755); err != nil {
			return err
		}
		return os.Rename(tmp.Name(), exe)
	}
}

// installMac swaps the running .app bundle for the one inside the .dmg.
func installMac(dmg, exe string) (bool, error) {
	app := filepath.Dir(filepath.Dir(filepath.Dir(exe)))
	if !strings.HasSuffix(app, ".app") || strings.Contains(app, "/AppTranslocation/") || strings.HasPrefix(app, "/Volumes/") {
		return false, errors.New("move Volley into the Applications folder, reopen it and try again")
	}
	mount, err := os.MkdirTemp("", "volley-mount-*")
	if err != nil {
		return false, err
	}
	if out, err := exec.Command("hdiutil", "attach", dmg, "-nobrowse", "-mountpoint", mount).CombinedOutput(); err != nil {
		return false, fmt.Errorf("cannot open the disk image: %s", out)
	}
	defer exec.Command("hdiutil", "detach", mount).Run() //nolint:errcheck

	found, _ := filepath.Glob(filepath.Join(mount, "*.app"))
	if len(found) == 0 {
		return false, errors.New("the disk image does not contain the app")
	}
	next, old := app+".new", app+".old"
	os.RemoveAll(next)
	os.RemoveAll(old)
	if out, err := exec.Command("cp", "-R", found[0], next).CombinedOutput(); err != nil {
		os.RemoveAll(next)
		return false, fmt.Errorf("cannot copy the new version: %s", out)
	}
	if err := os.Rename(app, old); err != nil {
		os.RemoveAll(next)
		return false, err
	}
	if err := os.Rename(next, app); err != nil {
		os.Rename(old, app) //nolint:errcheck // restore the previous version
		return false, err
	}
	os.RemoveAll(old)
	return true, exec.Command("open", "-n", app).Start()
}
