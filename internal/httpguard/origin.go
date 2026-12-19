// Package httpguard keeps service credentials on their intended HTTP origin.
package httpguard

import (
	"errors"
	"net/http"
	"net/url"
	"strings"
)

// SameOrigin includes the scheme and port, and rejects URL user information.
func SameOrigin(a, b *url.URL) bool {
	return a != nil && b != nil && a.User == nil && b.User == nil &&
		a.Host != "" && b.Host != "" &&
		(a.Scheme == "https" || a.Scheme == "http") &&
		strings.EqualFold(a.Scheme, b.Scheme) && strings.EqualFold(a.Host, b.Host)
}

// ResolveAPI accepts API paths and same-origin absolute pagination links.
func ResolveAPI(base, path string) (string, error) {
	b, err := url.Parse(base)
	if err != nil {
		return "", errors.New("invalid API origin")
	}
	u := path
	if strings.HasPrefix(path, "/") && !strings.HasPrefix(path, "//") {
		u = strings.TrimRight(base, "/") + path
	}
	p, err := url.Parse(u)
	if err != nil || !SameOrigin(b, p) {
		return "", errors.New("refusing API request outside its configured origin")
	}
	return u, nil
}

// SameOriginRedirect prevents credentials (including custom token headers and
// POST bodies) from being forwarded to another host, port, or scheme.
func SameOriginRedirect(req *http.Request, via []*http.Request) error {
	if len(via) >= 10 {
		return errors.New("stopped after 10 redirects")
	}
	if len(via) > 0 && !SameOrigin(via[0].URL, req.URL) {
		return errors.New("refusing cross-origin redirect")
	}
	return nil
}

// StreamRedirect allows CDN redirects, but never sends service credentials
// outside the initial origin or follows an HTTPS downgrade. Check the whole
// chain: net/http can restore initial headers on a later redirect.
func StreamRedirect(req *http.Request, via []*http.Request) error {
	if len(via) >= 10 {
		return errors.New("stopped after 10 redirects")
	}
	if req.URL.User != nil || (req.URL.Scheme != "http" && req.URL.Scheme != "https") {
		return errors.New("invalid stream redirect")
	}
	for _, prev := range via {
		if prev.URL.Scheme == "https" && req.URL.Scheme != "https" {
			return errors.New("refusing HTTPS downgrade")
		}
		if !SameOrigin(prev.URL, req.URL) {
			req.Header.Del("Authorization")
			req.Header.Del("Cookie")
		}
	}
	return nil
}
