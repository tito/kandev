package lifecycle

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	sprites "github.com/superfly/sprites-go"

	spritesutil "github.com/kandev/kandev/internal/sprites"
	"github.com/kandev/kandev/internal/task/models"
)

type recordingSpritesAPI struct {
	mu       sync.Mutex
	requests []string
	server   *httptest.Server
}

func newRecordingSpritesAPI(t *testing.T) *recordingSpritesAPI {
	t.Helper()
	api := &recordingSpritesAPI{}
	api.server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		api.mu.Lock()
		api.requests = append(api.requests, r.Method+" "+r.URL.Path)
		api.mu.Unlock()
		switch r.Method {
		case http.MethodGet:
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"name":"kandev-abc","status":"running"}`))
		case http.MethodDelete:
			w.WriteHeader(http.StatusNoContent)
		default:
			w.WriteHeader(http.StatusInternalServerError)
		}
	}))
	t.Cleanup(api.server.Close)
	return api
}

func (a *recordingSpritesAPI) seen() []string {
	a.mu.Lock()
	defer a.mu.Unlock()
	return append([]string(nil), a.requests...)
}

func requireSeen(t *testing.T, api *recordingSpritesAPI, want string) {
	t.Helper()
	for _, got := range api.seen() {
		if got == want {
			return
		}
	}
	t.Fatalf("replica requests = %v, want %q", api.seen(), want)
}

func restartedSpritesInstance(apiURL string) *ExecutorInstance {
	return &ExecutorInstance{
		InstanceID: "inst-1",
		Metadata: map[string]interface{}{
			MetadataKeySpriteName:              "kandev-abc",
			"env_secret_id_SPRITES_API_TOKEN":  "secret-1",
			spritesutil.ProfileConfigKeyAPIURL: apiURL,
		},
	}
}

func TestSpritesRemoteStatusUsesMetadataAPIURLAfterRestart(t *testing.T) {
	api := newRecordingSpritesAPI(t)
	r := newTestSpritesExecutor(&mockSecretStore{store: map[string]string{"secret-1": "tok"}})

	status, err := r.GetRemoteStatus(context.Background(), restartedSpritesInstance(api.server.URL))
	if err != nil {
		t.Fatalf("GetRemoteStatus: %v", err)
	}
	if status.State != "running" {
		t.Fatalf("state = %q", status.State)
	}
	requireSeen(t, api, "GET /v1/sprites/kandev-abc")
}

func TestSpritesRemoteStatusUsesCachedAPIURL(t *testing.T) {
	api := newRecordingSpritesAPI(t)
	r := newTestSpritesExecutor(nil)
	r.tokens["inst-1"] = "tok"
	r.apiURLs["inst-1"] = api.server.URL

	_, err := r.GetRemoteStatus(context.Background(), &ExecutorInstance{
		InstanceID: "inst-1",
		Metadata:   map[string]interface{}{MetadataKeySpriteName: "kandev-abc"},
	})
	if err != nil {
		t.Fatalf("GetRemoteStatus: %v", err)
	}
	requireSeen(t, api, "GET /v1/sprites/kandev-abc")
}

func TestSpritesTerminalStopDestroysOnMetadataAPIURLAfterRestart(t *testing.T) {
	api := newRecordingSpritesAPI(t)
	r := newTestSpritesExecutor(&mockSecretStore{store: map[string]string{"secret-1": "tok"}})
	instance := restartedSpritesInstance(api.server.URL)
	instance.StopReason = StopReasonCascadeArchive

	if err := r.StopInstance(context.Background(), instance, false); err != nil {
		t.Fatalf("StopInstance: %v", err)
	}
	requireSeen(t, api, "DELETE /v1/sprites/kandev-abc")
	if _, cached := r.apiURLs["inst-1"]; cached {
		t.Fatal("API URL cache must be cleared after destroy")
	}
}

func TestSpritesCreateInstanceUsesProfileAPIURL(t *testing.T) {
	api := newRecordingSpritesAPI(t)
	r := newTestSpritesExecutor(nil)

	_, err := r.CreateInstance(context.Background(), &ExecutorCreateRequest{
		InstanceID: "inst-1-0123456789",
		Env:        map[string]string{"SPRITES_API_TOKEN": "tok"},
		Metadata:   map[string]interface{}{spritesutil.ProfileConfigKeyAPIURL: api.server.URL},
	})
	if err == nil {
		t.Fatal("fake API rejects create, CreateInstance must fail")
	}
	requireSeen(t, api, "POST /v1/sprites")
}

func TestSpritesCreateInstanceRejectsInvalidAPIURL(t *testing.T) {
	r := newTestSpritesExecutor(nil)
	_, err := r.CreateInstance(context.Background(), &ExecutorCreateRequest{
		InstanceID: "inst-1-0123456789",
		Env:        map[string]string{"SPRITES_API_TOKEN": "tok"},
		Metadata:   map[string]interface{}{spritesutil.ProfileConfigKeyAPIURL: "ftp://x"},
	})
	if err == nil {
		t.Fatal("CreateInstance must reject an invalid API URL")
	}
}

func TestSpritesRecoveryUsesRecordAPIURL(t *testing.T) {
	r := newTestSpritesExecutor(&mockSecretStore{store: map[string]string{"secret-1": "tok"}})
	var gotURL string
	r.setSpritesClientFactory(func(token, apiURL string) *sprites.Client {
		gotURL = apiURL
		return sprites.New(token, sprites.WithBaseURL("http://127.0.0.1:1"), sprites.WithDisableControl())
	})
	record := &models.ExecutorRunning{Metadata: restartedSpritesInstance("https://replica.example").Metadata}

	r.inspectSavedSprite(context.Background(), record, "inst-1", "kandev-abc")
	if gotURL != "https://replica.example" {
		t.Fatalf("recovery API URL = %q", gotURL)
	}
}

func TestSpritesInstanceResultRecordsAPIURL(t *testing.T) {
	r := newTestSpritesExecutor(nil)
	req := &ExecutorCreateRequest{
		InstanceID: "inst-1",
		Metadata:   map[string]interface{}{spritesutil.ProfileConfigKeyAPIURL: "https://replica.example"},
	}
	inst := r.buildInstanceResult(req, "kandev-abc", &sprites.Sprite{}, 1234, nil, false)
	if got := getMetadataString(inst.Metadata, spritesutil.ProfileConfigKeyAPIURL); got != "https://replica.example" {
		t.Fatalf("instance metadata API URL = %q", got)
	}
	if !ShouldPersistMetadataKey(spritesutil.ProfileConfigKeyAPIURL) {
		t.Fatal("sprites_api_url must persist across restarts")
	}
}
