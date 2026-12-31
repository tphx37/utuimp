// Package releasebundle names the companion files in release archives and installs.
package releasebundle

import (
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
)

const (
	LibrespotLicense = "LICENSE-librespot"
	LibrespotNotices = "NOTICE-librespot.html"
)

func LibrespotName() string {
	if runtime.GOOS == "windows" {
		return "utuimp-librespot.exe"
	}
	return "utuimp-librespot"
}

var releaseVersion = regexp.MustCompile(`^[0-9]+\.[0-9]+\.[0-9]+([-+][A-Za-z0-9][A-Za-z0-9.+-]*)?$`)

// SupportDir keeps auto-updated companions separate by release, so a running
// Spotify process can keep using its own executable even on Windows.
func SupportDir(binDir, version string) string {
	version = strings.TrimPrefix(version, "v")
	if !releaseVersion.MatchString(version) {
		return ""
	}
	return filepath.Join(binDir, "utuimp-support", version)
}
