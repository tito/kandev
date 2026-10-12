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
	t.Setenv(apiURLEnv, "")
	rec := &hostRecorder{}
	c := NewClient("tok", sprites.WithHTTPClient(&http.Client{Transport: rec}))
	_, _ = c.ListSprites(context.Background(), nil)
	if rec.host != "api.sprites.dev" {
		t.Fatalf("host = %q, want api.sprites.dev", rec.host)
	}
}

func TestNewClient_EnvOverridesBaseURL(t *testing.T) {
	hit := make(chan string, 1)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hit <- r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"sprites":[]}`))
	}))
	defer srv.Close()
	t.Setenv(apiURLEnv, "  "+srv.URL+"  ")

	c := NewClient("tok")
	if _, err := c.ListSprites(context.Background(), nil); err != nil {
		t.Fatalf("ListSprites: %v", err)
	}
	select {
	case p := <-hit:
		if p != "/v1/sprites" {
			t.Fatalf("path = %q", p)
		}
	default:
		t.Fatal("override server not hit")
	}
}
