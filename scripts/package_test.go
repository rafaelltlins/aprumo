// Package scripts_test runs scripts/package.sh on dummy executables and checks
// the archives and checksums it writes (spec 003, contracts/release.md). It is
// skipped where sh, zip, tar or sha256sum is missing; GitHub's Ubuntu runner
// has them all.
package scripts_test

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

var platforms = []struct{ os, arch string }{
	{"windows", "amd64"}, {"windows", "arm64"},
	{"linux", "amd64"}, {"linux", "arm64"},
	{"darwin", "amd64"}, {"darwin", "arm64"},
}

func exeName(goos, arch string) string {
	name := "aprumo-" + goos + "-" + arch
	if goos == "windows" {
		name += ".exe"
	}
	return name
}

func archiveName(version, goos, arch string) string {
	ext := ".tar.gz"
	if goos == "windows" {
		ext = ".zip"
	}
	return "aprumo-" + version + "-" + goos + "-" + arch + ext
}

func TestPackage(t *testing.T) {
	for _, tool := range []string{"sh", "zip", "tar", "sha256sum"} {
		if _, err := exec.LookPath(tool); err != nil {
			t.Skipf("%s not found: %v", tool, err)
		}
	}
	const version = "1.2.3"
	dir := t.TempDir()
	exes := map[string][]byte{}
	for _, p := range platforms {
		name := exeName(p.os, p.arch)
		exes[name] = []byte("dummy executable for " + p.os + "/" + p.arch)
		if err := os.WriteFile(filepath.Join(dir, name), exes[name], 0o755); err != nil {
			t.Fatal(err)
		}
	}

	cmd := exec.Command("sh", "package.sh", version, dir)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("package.sh failed: %v\n%s", err, out)
	}

	license, err := os.ReadFile(filepath.Join("..", "LICENSE"))
	if err != nil {
		t.Fatal(err)
	}
	readme, err := os.ReadFile(filepath.Join("..", "README.md"))
	if err != nil {
		t.Fatal(err)
	}

	// The license is copied as an asset.
	if got, err := os.ReadFile(filepath.Join(dir, "LICENSE")); err != nil || !bytes.Equal(got, license) {
		t.Errorf("LICENSE in the folder: err %v, equal %v", err, bytes.Equal(got, license))
	}

	// Each archive holds the executable under its plain name, LICENSE and README.md.
	var assets []string
	for _, p := range platforms {
		exe := exeName(p.os, p.arch)
		archive := archiveName(version, p.os, p.arch)
		assets = append(assets, exe, archive)
		files := readArchive(t, filepath.Join(dir, archive))
		want := map[string][]byte{exe: exes[exe], "LICENSE": license, "README.md": readme}
		if len(files) != len(want) {
			t.Errorf("%s holds %d files, want %d: %v", archive, len(files), len(want), keys(files))
		}
		for name, content := range want {
			if got, ok := files[name]; !ok || !bytes.Equal(got, content) {
				t.Errorf("%s: %s missing or different", archive, name)
			}
		}
	}
	assets = append(assets, "LICENSE")
	sort.Strings(assets)

	// SHA256SUMS lists every other asset, sorted by name, in sha256sum format.
	sums, err := os.ReadFile(filepath.Join(dir, "SHA256SUMS"))
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(sums, []byte("\r")) {
		t.Error("SHA256SUMS has CR characters, want LF line endings")
	}
	lines := strings.Split(strings.TrimSuffix(string(sums), "\n"), "\n")
	if len(lines) != len(assets) {
		t.Fatalf("SHA256SUMS has %d lines, want %d:\n%s", len(lines), len(assets), sums)
	}
	for i, name := range assets {
		data, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		sum := sha256.Sum256(data)
		if want := hex.EncodeToString(sum[:]) + "  " + name; lines[i] != want {
			t.Errorf("SHA256SUMS line %d = %q, want %q", i+1, lines[i], want)
		}
	}
}

func TestPackageMissingExecutable(t *testing.T) {
	if _, err := exec.LookPath("sh"); err != nil {
		t.Skipf("sh not found: %v", err)
	}
	cmd := exec.Command("sh", "package.sh", "1.2.3", t.TempDir())
	if out, err := cmd.CombinedOutput(); err == nil {
		t.Errorf("package.sh succeeded on an empty folder, want an error\n%s", out)
	}
}

// readArchive returns the regular files of a .zip or .tar.gz archive by name.
func readArchive(t *testing.T, path string) map[string][]byte {
	t.Helper()
	files := map[string][]byte{}
	if strings.HasSuffix(path, ".zip") {
		r, err := zip.OpenReader(path)
		if err != nil {
			t.Fatal(err)
		}
		defer r.Close()
		for _, f := range r.File {
			rc, err := f.Open()
			if err != nil {
				t.Fatal(err)
			}
			data, err := io.ReadAll(rc)
			rc.Close()
			if err != nil {
				t.Fatal(err)
			}
			files[f.Name] = data
		}
		return files
	}
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	gz, err := gzip.NewReader(f)
	if err != nil {
		t.Fatal(err)
	}
	tr := tar.NewReader(gz)
	for {
		h, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		if h.Typeflag != tar.TypeReg {
			continue
		}
		data, err := io.ReadAll(tr)
		if err != nil {
			t.Fatal(err)
		}
		files[h.Name] = data
	}
	return files
}

func keys(m map[string][]byte) []string {
	var k []string
	for name := range m {
		k = append(k, name)
	}
	sort.Strings(k)
	return k
}
