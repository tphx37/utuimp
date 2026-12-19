package tap

import (
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
)

func TestWaveOutBufferLifetimeOnDriverErrors(t *testing.T) {
	cc, err := exec.LookPath("gcc")
	if err != nil {
		cc, err = exec.LookPath("cc")
	}
	if err != nil {
		t.Skip("no C compiler")
	}
	binary := filepath.Join(t.TempDir(), "waveout-test")
	if runtime.GOOS == "windows" {
		binary += ".exe"
	}
	if output, err := exec.Command(cc, "-std=c11", "-Wall", "-Wextra", "-Werror", "testdata/waveout.c", "-o", binary).CombinedOutput(); err != nil { // #nosec G204 -- fixed test source and compiler from PATH.
		t.Fatalf("compile waveOut lifetime test: %v\n%s", err, output)
	}
	if output, err := exec.Command(binary).CombinedOutput(); err != nil { // #nosec G204 -- the test executable just built above.
		t.Fatalf("waveOut lifetime test: %v\n%s", err, output)
	}
}
