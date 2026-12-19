package gfx

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
)

func TestSharedFramesDoNotFollowSymlinks(t *testing.T) {
	old := shmDir
	shmDir = t.TempDir()
	t.Cleanup(func() { shmDir = old })
	victimDir := t.TempDir()
	victim := filepath.Join(victimDir, "victim")
	if err := os.WriteFile(victim, []byte("keep me"), 0600); err != nil {
		t.Fatal(err)
	}
	for _, upload := range []bool{false, true} {
		t.Run(fmt.Sprint(upload), func(t *testing.T) {
			id := 400
			if upload {
				id++
			}
			link := filepath.Join(shmDir, fmt.Sprintf("utuimp-%d-%d-1", os.Getpid(), id))
			if err := os.Symlink(victim, link); err != nil {
				t.Skip(err)
			}
			im := &Image{ID: id}
			defer im.Delete()
			if upload {
				if _, ok := im.Upload(Shm, []byte{1, 2, 3}, 1, 1); !ok {
					t.Fatal("upload failed")
				}
			} else {
				if _, err := im.Frame(Shm, []byte{1, 2, 3}, 1, 1, 0, 0, 1, 1); err != nil {
					t.Fatal(err)
				}
			}
			data, err := fs.ReadFile(os.DirFS(victimDir), "victim")
			if err != nil || string(data) != "keep me" {
				t.Fatalf("victim overwritten: %q, %v", data, err)
			}
			st, err := os.Stat(im.sent[0])
			if err != nil {
				t.Fatal(err)
			}
			if st.Mode().Perm() != 0600 {
				t.Fatalf("permissions = %o", st.Mode().Perm())
			}
		})
	}
}
