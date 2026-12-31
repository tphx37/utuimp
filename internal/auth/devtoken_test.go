package auth

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/tphx37/utuimp/internal/config"
)

func TestResolveDeveloperToken(t *testing.T) {
	origDev := devToken
	t.Cleanup(func() { devToken = origDev })

	t.Run("embedded token takes precedence", func(t *testing.T) {
		devToken = "embedded.tok.en" //nolint:gosec // G101: test value, not a real credential
		cfg := &config.Config{AppleDeveloperToken: "stale"}
		if err := ResolveDeveloperToken(cfg); err != nil || cfg.AppleDeveloperToken != "embedded.tok.en" {
			t.Errorf("got %q, %v", cfg.AppleDeveloperToken, err)
		}
	})

	t.Run("uses the configured token", func(t *testing.T) {
		devToken = ""
		cfg := &config.Config{AppleDeveloperToken: testAppleDeveloperToken}
		if err := ResolveDeveloperToken(cfg); err != nil || cfg.AppleDeveloperToken != testAppleDeveloperToken {
			t.Errorf("got %q, %v", cfg.AppleDeveloperToken, err)
		}
	})
}

func TestResolveDeveloperTokenRetiresLegacyImports(t *testing.T) {
	cache := t.TempDir()
	t.Setenv("XDG_CACHE_HOME", cache)
	t.Setenv("LOCALAPPDATA", cache)
	t.Setenv("HOME", cache)
	if err := os.MkdirAll(filepath.Dir(cachePath()), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(cachePath(), []byte(`{"token":"`+testAppleDeveloperToken+`"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, source := range []string{"", "vibez"} {
		cfg := &config.Config{AppleTokenSource: source, AppleDeveloperToken: testAppleDeveloperToken, AppleUserToken: "old-session"}
		if err := ResolveDeveloperToken(cfg); err != ErrDeveloperTokenRequired || cfg.AppleDeveloperToken != "" || cfg.AppleUserToken != "" {
			t.Fatalf("legacy source %q: token retained or missing error: %v", source, err)
		}
	}
	// Explicit own credentials remain usable, even if an old cache exists.
	cfg := &config.Config{AppleTokenSource: config.AppleTokenOwn, AppleDeveloperToken: testAppleDeveloperToken, AppleUserToken: "own-session"}
	if err := ResolveDeveloperToken(cfg); err != nil || cfg.AppleDeveloperToken != testAppleDeveloperToken || cfg.AppleUserToken != "own-session" || DeveloperTokenInfo().Source != SourceOwn {
		t.Fatalf("own credentials were changed: %v", err)
	}
}
