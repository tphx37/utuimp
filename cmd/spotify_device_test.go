package cmd

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/tphx37/utuimp/internal/config"
	"github.com/tphx37/utuimp/internal/player/mux"
	"github.com/tphx37/utuimp/internal/player/spotifyconnect"
	"github.com/tphx37/utuimp/internal/tui"
)

// Exercise actual Connect discovery only on explicit request. Do not start playback.
func TestLiveSpotifyDevice(t *testing.T) {
	home := os.Getenv("UTUIMP_TEST_SPOTIFY_HOME")
	if !filepath.IsAbs(home) {
		t.Skip("requires a signed-in Spotify account")
	}
	t.Setenv("XDG_CACHE_HOME", filepath.Join(home, ".cache"))
	path := filepath.Join(home, ".config", "utuimp", "config.json")
	if _, err := fs.Stat(os.DirFS(home), ".config/utuimp/config.json"); err != nil {
		t.Fatal(err)
	}
	prev := cfgFile
	cfgFile = path
	defer func() { cfgFile = prev }()
	cfg, err := config.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.SpotifyToken == "" || !spotifyconnect.HasCredentials(spotifyCacheDir()) {
		t.Fatal("sign in to Spotify and librespot first")
	}
	env := &engineEnv{mux: mux.New(0)}
	defer env.close()
	ready := false
	startSpotifyEngine(cfg, func(msg tea.Msg) {
		switch v := msg.(type) {
		case tui.InitErrMsg:
			t.Errorf("Spotify initialization: %v", v.Err)
		case tui.EngineReadyMsg:
			ready = strings.HasSuffix(v.Backend, " · librespot")
			if !ready {
				t.Errorf("no local device: %s", v.Notice)
			}
		}
	}, env, 0)
	if !ready {
		t.Error("could not confirm local Spotify Connect registration")
	}
}
