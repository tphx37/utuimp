package updater

import (
	"archive/zip"
	"os"
	"path/filepath"
	"testing"

	"github.com/tphx37/utuimp/internal/releasebundle"
)

func TestInstallCompanionKeepsRunningVersionsSeparate(t *testing.T) {
	binDir := t.TempDir()
	name := releasebundle.LibrespotName()
	makeArchive := func(dir, contents string, notices bool) string {
		t.Helper()
		path := filepath.Join(dir, "release.zip")
		f, err := os.Create(path) //nolint:gosec // fixed filename in t.TempDir
		if err != nil {
			t.Fatal(err)
		}
		z := zip.NewWriter(f)
		files := map[string]string{name: contents}
		if notices {
			files[releasebundle.LibrespotLicense] = "MIT license"
			files[releasebundle.LibrespotNotices] = "Dependency notices"
		}
		for name, content := range files {
			w, err := z.Create(name)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := w.Write([]byte(content)); err != nil {
				t.Fatal(err)
			}
		}
		if err := z.Close(); err != nil {
			t.Fatal(err)
		}
		if err := f.Close(); err != nil {
			t.Fatal(err)
		}
		return path
	}
	for i, tag := range []string{"v5.0.1", "v5.0.2"} {
		archive := makeArchive(t.TempDir(), tag, true)
		// Preparing again after an interrupted main executable replacement is safe.
		for range 2 {
			if err := installCompanion(archive, binDir, tag); err != nil {
				t.Fatal(err)
			}
		}
		if i == 1 {
			path := filepath.Join(releasebundle.SupportDir(binDir, "5.0.1"), name)
			if data, err := os.ReadFile(path); err != nil || string(data) != "v5.0.1" { //nolint:gosec // fixed filename in t.TempDir
				t.Fatalf("previous companion replaced: %q, %v", data, err)
			}
		}
	}
	incomplete := makeArchive(t.TempDir(), "incomplete", false)
	if err := installCompanion(incomplete, binDir, "v5.0.3"); err == nil {
		t.Fatal("installed a companion without notices")
	}
	if _, err := os.Stat(releasebundle.SupportDir(binDir, "v5.0.3")); !os.IsNotExist(err) {
		t.Fatalf("found incomplete companion directory: %v", err)
	}
}
