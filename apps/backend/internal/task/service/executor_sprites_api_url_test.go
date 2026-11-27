package service

import (
	"testing"

	"github.com/stretchr/testify/require"

	spritesutil "github.com/kandev/kandev/internal/sprites"
)

func TestExecutorProfileSpritesAPIURLValidatedOnCreateAndUpdate(t *testing.T) {
	svc, _, _ := createTestService(t)
	executor := offlineBudgetExecutor(t, svc)

	for _, bad := range []string{"ftp://x", "not a url", "https://"} {
		_, err := svc.CreateExecutorProfile(t.Context(), &CreateExecutorProfileRequest{
			ExecutorID: executor.ID, Name: "bad " + bad, Config: map[string]string{spritesutil.ProfileConfigKeyAPIURL: bad},
		})
		require.ErrorIs(t, err, ErrInvalidExecutorConfig, bad)
		require.ErrorIs(t, err, spritesutil.ErrInvalidAPIURL, bad)
	}

	profile, err := svc.CreateExecutorProfile(t.Context(), &CreateExecutorProfileRequest{
		ExecutorID: executor.ID, Name: "good", Config: map[string]string{spritesutil.ProfileConfigKeyAPIURL: "http://127.0.0.1:8080"},
	})
	require.NoError(t, err)

	_, err = svc.UpdateExecutorProfile(t.Context(), profile.ID, &UpdateExecutorProfileRequest{
		Config: map[string]string{spritesutil.ProfileConfigKeyAPIURL: "ftp://x"},
	})
	require.ErrorIs(t, err, spritesutil.ErrInvalidAPIURL)

	_, err = svc.UpdateExecutorProfile(t.Context(), profile.ID, &UpdateExecutorProfileRequest{
		Config: map[string]string{spritesutil.ProfileConfigKeyAPIURL: ""},
	})
	require.NoError(t, err)
}
