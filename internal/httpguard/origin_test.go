package httpguard

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
)

func TestResolveAPI(t *testing.T) {
	for _, path := range []string{"/me", "https://api.example/v1/me?offset=2"} {
		if _, err := ResolveAPI("https://api.example/v1", path); err != nil {
			t.Errorf("%q: %v", path, err)
		}
	}
	for _, path := range []string{"https://evil.example/me", "http://api.example/me", "https://api.example:444/me", "https://user@api.example/me", "//evil.example/me", "https://api.example.evil/me", "file:///etc/passwd"} {
		if _, err := ResolveAPI("https://api.example/v1", path); err == nil {
			t.Errorf("accepted %q", path)
		}
	}
}

func TestSameOriginRedirectBlocksBeforeSendingSecrets(t *testing.T) {
	reached := false
	dst := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { reached = true }))
	defer dst.Close()
	src := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, dst.URL, http.StatusTemporaryRedirect)
	}))
	defer src.Close()
	req, _ := http.NewRequest(http.MethodGet, src.URL, nil)
	req.Header.Set("Music-User-Token", "secret")
	client := &http.Client{CheckRedirect: SameOriginRedirect}
	if resp, err := client.Do(req); err == nil {
		_ = resp.Body.Close()
		t.Fatal("cross-origin redirect accepted")
	}
	if reached {
		t.Fatal("redirect target received a request")
	}
}

func TestStreamRedirect(t *testing.T) {
	request := func(u string) *http.Request {
		r, _ := http.NewRequest(http.MethodGet, u, nil)
		r.Header.Set("Authorization", "secret")
		r.Header.Set("Cookie", "secret")
		return r
	}
	for _, tt := range []struct {
		name         string
		via          []string
		dest         string
		fail, secret bool
	}{
		{"same", []string{"https://api.example/a"}, "https://api.example/b", false, true},
		{"cdn", []string{"https://api.example/a"}, "https://cdn.example/b", false, false},
		{"port", []string{"https://api.example/a"}, "https://api.example:444/b", false, false},
		{"round trip", []string{"https://api.example/a", "https://cdn.example/b"}, "https://api.example/c", false, false},
		{"downgrade", []string{"https://api.example/a"}, "http://api.example/b", true, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var via []*http.Request
			for _, u := range tt.via {
				via = append(via, request(u))
			}
			req := request(tt.dest)
			err := StreamRedirect(req, via)
			if (err != nil) != tt.fail {
				t.Fatalf("error = %v", err)
			}
			if err == nil && ((req.Header.Get("Authorization") != "") != tt.secret || (req.Header.Get("Cookie") != "") != tt.secret) {
				t.Fatal("incorrect credential forwarding")
			}
		})
	}
}

func TestSameOrigin(t *testing.T) {
	a, _ := url.Parse("https://api.example")
	b, _ := url.Parse("https://API.EXAMPLE/path")
	if !SameOrigin(a, b) {
		t.Fatal("host names are case insensitive")
	}
}
