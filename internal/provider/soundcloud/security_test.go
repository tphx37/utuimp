package soundcloud

import (
	"context"
	"html"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"testing"
	"time"
)

func TestAPICredentialsRequireSameOrigin(t *testing.T) {
	c := NewClient(App{}, Token{AccessToken: "secret"}, nil)
	for _, u := range []string{"http://api.soundcloud.com/tracks", "https://user@api.soundcloud.com/tracks", "https://api.soundcloud.com:444/tracks"} {
		if c.isAPI(u) {
			t.Errorf("would send credentials to %q", u)
		}
	}
	if !c.isAPI("https://api.soundcloud.com/tracks") {
		t.Fatal("API rejected")
	}
}

func TestCDNRedirectDoesNotReceiveToken(t *testing.T) {
	reached := false
	cdn := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		reached = true
		if r.Header.Get("Authorization") != "" {
			t.Error("CDN received API token")
		}
	}))
	defer cdn.Close()
	c, _ := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") == "" {
			t.Error("API did not receive token")
		}
		http.Redirect(w, r, cdn.URL, http.StatusFound)
	})
	resp, err := c.do(context.Background(), http.MethodGet, "/stream", nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	_ = resp.Body.Close()
	if !reached {
		t.Fatal("CDN redirect failed")
	}
}

func TestTokenExchangeRejectsCrossOriginRedirect(t *testing.T) {
	reached := false
	dst := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { reached = true }))
	defer dst.Close()
	src := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, dst.URL, http.StatusTemporaryRedirect)
	}))
	defer src.Close()
	old := secureURL
	secureURL = src.URL
	defer func() { secureURL = old }()
	_, err := tokenRequest(context.Background(), url.Values{"refresh_token": {"secret"}})
	if err == nil {
		t.Fatal("token POST followed a foreign redirect")
	}
	if reached {
		t.Fatal("refresh token sent to foreign host")
	}
}

func TestLoginIgnoresInvalidState(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	base := "http://" + listener.Addr().String() + "/"
	callback := base + "callback"
	_ = listener.Close()
	tokenServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		if r.PostForm.Get("code") != "valid-code" {
			t.Error("wrong code exchanged")
		}
		_, _ = w.Write([]byte(`{"access_token":"ok"}`))
	}))
	defer tokenServer.Close()
	oldSecure, oldRedirect := secureURL, redirectURI
	secureURL, redirectURI = tokenServer.URL, callback
	defer func() { secureURL, redirectURI = oldSecure, oldRedirect }()
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	client := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	get := func(path string) (*http.Response, error) {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, base+path, nil)
		if err != nil {
			return nil, err
		}
		return client.Do(req)
	}
	open := func(start string) error {
		if start != base {
			t.Errorf("unexpected login URL %q", start)
			return nil
		}
		resp, err := get("")
		if err != nil {
			return err
		}
		body, err := io.ReadAll(resp.Body)
		_ = resp.Body.Close()
		if err != nil {
			return err
		}
		match := regexp.MustCompile(`id="go" href="([^"]+)"`).FindSubmatch(body)
		if match == nil {
			t.Error("missing consent link")
			return nil
		}
		consent, err := url.Parse(html.UnescapeString(string(match[1])))
		if err != nil {
			return err
		}
		resp, err = get("callback?state=wrong&code=attacker")
		if err != nil {
			return err
		}
		_ = resp.Body.Close()
		if resp.StatusCode != http.StatusBadRequest {
			t.Errorf("invalid state: HTTP %d", resp.StatusCode)
		}
		resp, err = get("callback?code=valid-code&state=" + url.QueryEscape(consent.Query().Get("state")))
		if err == nil {
			_ = resp.Body.Close()
		}
		return err
	}
	tok, err := Login(ctx, App{ClientID: "id", ClientSecret: "secret"}, open)
	if err != nil || tok == nil || tok.AccessToken != "ok" {
		t.Fatalf("login failed: %v", err)
	}
}
