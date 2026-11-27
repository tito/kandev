package sprites

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	sprites "github.com/superfly/sprites-go"
)

type hostRecorder struct{ host string }

func (h *hostRecorder) RoundTrip(r *http.Request) (*http.Response, error) {
	h.host = r.URL.Host
	return nil, http.ErrUseLastResponse
}

func TestNewClient_DefaultBaseURL(t *testing.T) {
	rec := &hostRecorder{}
	c := NewClient("tok", "  ", sprites.WithHTTPClient(&http.Client{Transport: rec}))
	_, _ = c.ListSprites(context.Background(), nil)
	if rec.host != "api.sprites.dev" {
		t.Fatalf("host = %q, want api.sprites.dev", rec.host)
	}
}

func TestNewClient_UsesAPIURL(t *testing.T) {
	srv, hits := newFakeSpritesAPI(t)
	c := NewClient("tok", "  "+srv.URL+"  ")
	if _, err := c.ListSprites(context.Background(), nil); err != nil {
		t.Fatalf("ListSprites: %v", err)
	}
	if got := <-hits; got != "/v1/sprites" {
		t.Fatalf("path = %q", got)
	}
}

func TestValidateAPIURL(t *testing.T) {
	cases := map[string]bool{
		"":                      true,
		"  ":                    true,
		"https://h":             true,
		"http://127.0.0.1:8080": true,
		" https://api.x/v ":     true,
		"ftp://x":               false,
		"x":                     false,
		"not a url":             false,
		"https://":              false,
		"/relative":             false,
	}
	for raw, ok := range cases {
		err := ValidateAPIURL(raw)
		if ok && err != nil {
			t.Errorf("ValidateAPIURL(%q) = %v, want nil", raw, err)
		}
		if !ok && err == nil {
			t.Errorf("ValidateAPIURL(%q) = nil, want error", raw)
		}
	}
}

func newFakeSpritesAPI(t *testing.T) (*httptest.Server, chan string) {
	t.Helper()
	hits := make(chan string, 16)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits <- r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"sprites":[]}`))
	}))
	t.Cleanup(srv.Close)
	return srv, hits
}
