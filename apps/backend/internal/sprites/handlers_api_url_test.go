package sprites

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"

	"github.com/kandev/kandev/internal/common/logger"
	"github.com/kandev/kandev/internal/secrets"
	ws "github.com/kandev/kandev/pkg/websocket"
)

type fixedSecretStore struct {
	secrets.SecretStore
	value string
}

func (s fixedSecretStore) Reveal(context.Context, string) (string, error) { return s.value, nil }

func newAPIURLTestRouter(t *testing.T) *gin.Engine {
	t.Helper()
	gin.SetMode(gin.TestMode)
	log, err := logger.NewFromZap(zap.NewNop())
	require.NoError(t, err)
	router := gin.New()
	NewHandler(fixedSecretStore{value: "tok"}, log).registerHTTP(router)
	return router
}

func TestHTTPStatusUsesAPIURL(t *testing.T) {
	srv, hits := newFakeSpritesAPI(t)
	router := newAPIURLTestRouter(t)

	rec := httptest.NewRecorder()
	q := url.Values{"secret_id": {"s1"}, "api_url": {srv.URL}}
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/sprites/status?"+q.Encode(), nil))

	require.Equal(t, http.StatusOK, rec.Code)
	var status SpritesStatus
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &status))
	require.True(t, status.Connected, status.Error)
	require.Equal(t, "/v1/sprites", <-hits)
}

func TestHTTPHandlersRejectInvalidAPIURL(t *testing.T) {
	router := newAPIURLTestRouter(t)
	q := url.Values{"secret_id": {"s1"}, "api_url": {"ftp://x"}, "sprite_name": {"kandev-a"}}.Encode()
	routes := []struct{ method, path string }{
		{http.MethodGet, "/api/v1/sprites/status"},
		{http.MethodGet, "/api/v1/sprites/instances"},
		{http.MethodDelete, "/api/v1/sprites/instances/kandev-a"},
		{http.MethodDelete, "/api/v1/sprites/instances"},
		{http.MethodPost, "/api/v1/sprites/test"},
		{http.MethodGet, "/api/v1/sprites/network-policies"},
		{http.MethodPut, "/api/v1/sprites/network-policies"},
	}
	for _, r := range routes {
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, httptest.NewRequest(r.method, r.path+"?"+q, nil))
		require.Equal(t, http.StatusBadRequest, rec.Code, r.method+" "+r.path)
	}
}

func TestWSTestUsesAPIURL(t *testing.T) {
	srv, hits := newFakeSpritesAPI(t)
	log, err := logger.NewFromZap(zap.NewNop())
	require.NoError(t, err)
	h := NewHandler(fixedSecretStore{value: "tok"}, log)

	payload, err := json.Marshal(map[string]string{"secret_id": "s1", "api_url": srv.URL})
	require.NoError(t, err)
	resp, err := h.wsTest(context.Background(), newTestMessage(ws.ActionSpritesTest, string(payload)))
	require.NoError(t, err)

	var result SpritesTestResult
	require.NoError(t, json.Unmarshal(resp.Payload, &result))
	require.True(t, result.Success, result.Error)
	require.Equal(t, "/v1/sprites", <-hits)
}

func TestWSHandlersRejectInvalidAPIURL(t *testing.T) {
	h := newTestHandler(t)
	payload := `{"secret_id":"s1","api_url":"not a url","sprite_name":"kandev-a","name":"kandev-a"}`
	handlers := map[string]wsHandler{
		ws.ActionSpritesStatus:              h.wsStatus,
		ws.ActionSpritesInstancesList:       h.wsListInstances,
		ws.ActionSpritesInstancesDestroy:    h.wsDestroyInstance,
		ws.ActionSpritesTest:                h.wsTest,
		ws.ActionSpritesNetworkPolicyGet:    h.wsGetNetworkPolicy,
		ws.ActionSpritesNetworkPolicyUpdate: h.wsUpdateNetworkPolicy,
	}
	for action, fn := range handlers {
		resp, err := fn(context.Background(), newTestMessage(action, payload))
		require.NoError(t, err)
		requireErrorPayload(t, resp, action, ws.ErrorCodeBadRequest)
	}
}
