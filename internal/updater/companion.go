package updater

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/tphx37/utuimp/internal/releasebundle"
)

// installCompanion prepares the verified bundle before switching executables.
// Releases built without a companion continue to use system librespot.
func installCompanion(archive, binDir, tag string) error {
	stage, err := os.MkdirTemp(binDir, ".utuimp-support-")
	if err != nil {
		return err
	}
	defer func() { _ = os.RemoveAll(stage) }()

	binary := releasebundle.LibrespotName()
	if err := extractBinary(archive, binary, filepath.Join(stage, binary)); err != nil {
		if errors.Is(err, errArchiveEntryMissing) {
			return nil
		}
		return err
	}
	if err := os.Chmod(filepath.Join(stage, binary), 0o755); err != nil { //nolint:gosec // executable
		return err
	}
	for _, name := range []string{releasebundle.LibrespotLicense, releasebundle.LibrespotNotices} {
		path := filepath.Join(stage, name)
		if err := extractBinary(archive, name, path); err != nil {
			return err
		}
		if err := os.Chmod(path, 0o600); err != nil {
			return err
		}
	}

	target := releasebundle.SupportDir(binDir, tag)
	if target == "" {
		return fmt.Errorf("invalid release version %q", tag)
	}
	if err := os.MkdirAll(filepath.Dir(target), 0o700); err != nil {
		return err
	}
	if err := os.Rename(stage, target); err != nil {
		// A previous attempt may already have prepared this release.
		for _, name := range []string{binary, releasebundle.LibrespotLicense, releasebundle.LibrespotNotices} {
			want, stageErr := os.ReadFile(filepath.Join(stage, name)) //nolint:gosec // verified, fixed archive entry
			info, targetErr := os.Lstat(filepath.Join(target, name))
			if stageErr != nil || targetErr != nil || !info.Mode().IsRegular() || info.Size() != int64(len(want)) {
				return err
			}
			got, readErr := os.ReadFile(filepath.Join(target, name)) //nolint:gosec // fixed name and size checked
			if readErr != nil || !bytes.Equal(want, got) {
				return err
			}
		}
	}
	return nil
}
