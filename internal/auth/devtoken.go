package auth

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/tphx37/utuimp/internal/config"
)

// devToken is the Apple Music developer JWT injected at build time via -ldflags:
//
//	-X 'github.com/tphx37/utuimp/internal/auth.devToken=<jwt>'
//
// When empty the user must set apple_developer_token in their config file.
var devToken string //nolint:gochecknoglobals // intentionally set via ldflags

// appleDeveloperTokenProblem checks the public JWT fields Apple requires
// before a token is sent to MusicKit. A three-part token with only an exp
// claim is syntactically a JWT, but Apple rejects it as an invalid token.
func appleDeveloperTokenProblem(tok string) string {
	parts := strings.Split(tok, ".")
	if len(parts) != 3 {
		return "expected a signed JWT with three parts"
	}
	decode := func(part string, dst any) bool {
		raw, err := base64.RawURLEncoding.DecodeString(strings.TrimRight(part, "="))
		return err == nil && json.Unmarshal(raw, dst) == nil
	}
	var header struct {
		Alg string `json:"alg"`
		Kid string `json:"kid"`
	}
	if !decode(parts[0], &header) {
		return "could not read the JWT header"
	}
	if header.Alg != "ES256" || header.Kid == "" {
		return "JWT must use ES256 and include Apple's key ID (kid)"
	}
	var claims struct {
		Iss string `json:"iss"`
		Iat int64  `json:"iat"`
		Exp int64  `json:"exp"`
	}
	if !decode(parts[1], &claims) {
		return "could not read the JWT claims"
	}
	if claims.Iss == "" || claims.Iat == 0 || claims.Exp == 0 {
		return "JWT must include the issuer (iss), issued-at time (iat), and expiry (exp)"
	}
	if !time.Unix(claims.Exp, 0).After(time.Now()) {
		return "JWT has expired"
	}
	return ""
}

// cachePath locates the cache written by older versions.
func cachePath() string {
	d, err := os.UserCacheDir()
	if err != nil || d == "" {
		return ""
	}
	return filepath.Join(d, "utuimp", "devtoken.json")
}

// legacyCachedToken reads the old imported-token cache for migration only.
func legacyCachedToken() string {
	path := cachePath()
	if path == "" {
		return ""
	}
	data, err := os.ReadFile(path) //nolint:gosec // G304: fixed path under the user cache dir
	if err != nil {
		return ""
	}
	var cached struct {
		Token string `json:"token"`
	}
	if json.Unmarshal(data, &cached) != nil {
		return ""
	}
	return cached.Token
}

// Where a developer token came from (TokenInfo.Source).
const (
	SourceBuild = "build" // built into the binary from the builder's own key
	SourceOwn   = "own"   // apple_developer_token the user put in the config
)

// ErrDeveloperTokenRequired means the user must supply a MusicKit token.
var ErrDeveloperTokenRequired = errors.New("apple music requires your own developer token: set apple_developer_token in the config (see docs/apple-music-tokens.md). Local files on macOS work without a token")

// BuiltIn reports whether the builder supplied a developer token.
func BuiltIn() bool { return devToken != "" }

// TokenInfo says whose developer token is in use.
type TokenInfo struct {
	Source  string    // one of the Source constants; "" when there is no token
	Expires time.Time // zero when unknown
}

var (
	tokenInfoMu sync.Mutex //nolint:gochecknoglobals
	tokenInfo   TokenInfo  //nolint:gochecknoglobals
)

func setTokenInfo(source, tok string) {
	tokenInfoMu.Lock()
	defer tokenInfoMu.Unlock()
	tokenInfo = TokenInfo{Source: source, Expires: jwtExpiry(tok)}
}

// DeveloperTokenInfo reports the source and expiry of the token the last
// ResolveDeveloperToken settled on.
func DeveloperTokenInfo() TokenInfo {
	tokenInfoMu.Lock()
	defer tokenInfoMu.Unlock()
	return tokenInfo
}

// ResolveDeveloperToken chooses a locally embedded or user-configured token.
func ResolveDeveloperToken(cfg *config.Config) error {
	if BuiltIn() {
		cfg.AppleDeveloperToken = devToken
		setTokenInfo(SourceBuild, devToken)
		return nil
	}
	// A token matching the old cache is a legacy import unless marked as the user's own.
	if cfg.AppleTokenSource == "vibez" || (cfg.AppleTokenSource != config.AppleTokenOwn &&
		cfg.AppleDeveloperToken != "" && cfg.AppleDeveloperToken == legacyCachedToken()) {
		cfg.AppleDeveloperToken, cfg.AppleUserToken, cfg.AppleTokenSource = "", "", ""
	}
	if cfg.AppleDeveloperToken == "" {
		setTokenInfo("", "")
		return ErrDeveloperTokenRequired
	}
	if problem := appleDeveloperTokenProblem(cfg.AppleDeveloperToken); problem != "" {
		setTokenInfo("", "")
		cfg.AppleDeveloperToken = ""
		return fmt.Errorf("invalid Apple Music developer token: %s", problem)
	}
	setTokenInfo(SourceOwn, cfg.AppleDeveloperToken)
	return nil
}

// jwtExpiry reads the public expiry claim; zero when unavailable.
func jwtExpiry(tok string) time.Time {
	parts := strings.Split(tok, ".")
	if len(parts) != 3 {
		return time.Time{}
	}
	raw, err := base64.RawURLEncoding.DecodeString(strings.TrimRight(parts[1], "="))
	if err != nil {
		return time.Time{}
	}
	var claims struct {
		Exp int64 `json:"exp"`
	}
	if json.Unmarshal(raw, &claims) != nil || claims.Exp == 0 {
		return time.Time{}
	}
	return time.Unix(claims.Exp, 0)
}
