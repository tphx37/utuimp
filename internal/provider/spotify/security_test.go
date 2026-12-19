package spotify

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
)

func TestPaginationCannotExfiltrateToken(t *testing.T) {
	reached := false
	attacker := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { reached = true }))
	defer attacker.Close()
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"items":[],"next":"` + attacker.URL + `/steal"}`))
	})
	if _, err := New(c).GetLibraryTracks(context.Background()); err == nil {
		t.Fatal("foreign pagination URL accepted")
	}
	if reached {
		t.Fatal("foreign server was contacted")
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
	old := accountsURL
	accountsURL = src.URL
	defer func() { accountsURL = old }()
	_, err := tokenRequest(context.Background(), url.Values{"refresh_token": {"secret"}})
	if err == nil {
		t.Fatal("token POST followed a foreign redirect")
	}
	if reached {
		t.Fatal("refresh token sent to foreign host")
	}
}
