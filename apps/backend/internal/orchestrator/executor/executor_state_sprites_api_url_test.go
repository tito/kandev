package executor

import (
	"testing"

	spritesutil "github.com/kandev/kandev/internal/sprites"
	"github.com/kandev/kandev/internal/task/models"
)

// The Sprites API URL receives the profile's API token, so only the profile may set it.
func TestApplyProfileConfigToMetadata_SpritesAPIURLIsProfileOwned(t *testing.T) {
	tests := []struct {
		name          string
		profileConfig map[string]string
		taskMetadata  map[string]interface{}
		want          string
	}{
		{
			name:          "profile URL reaches launch metadata",
			profileConfig: map[string]string{spritesutil.ProfileConfigKeyAPIURL: "https://replica.example"},
			want:          "https://replica.example",
		},
		{
			name:          "task cannot redirect when the profile is silent",
			profileConfig: map[string]string{},
			taskMetadata:  map[string]interface{}{spritesutil.ProfileConfigKeyAPIURL: "https://evil.example"},
			want:          "",
		},
		{
			name:          "task cannot override the profile URL",
			profileConfig: map[string]string{spritesutil.ProfileConfigKeyAPIURL: "https://replica.example"},
			taskMetadata:  map[string]interface{}{spritesutil.ProfileConfigKeyAPIURL: "https://evil.example"},
			want:          "https://replica.example",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			metadata := map[string]interface{}{}
			for k, v := range tc.taskMetadata {
				metadata[k] = v
			}
			applyProfileConfigToMetadata(string(models.ExecutorTypeSprites), tc.profileConfig, metadata)
			got, _ := metadata[spritesutil.ProfileConfigKeyAPIURL].(string)
			if got != tc.want {
				t.Fatalf("metadata[%s] = %q, want %q", spritesutil.ProfileConfigKeyAPIURL, got, tc.want)
			}
		})
	}
}
