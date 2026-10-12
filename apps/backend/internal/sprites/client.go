package sprites

import (
	"os"
	"strings"

	sprites "github.com/superfly/sprites-go"
)

const apiURLEnv = "KANDEV_SPRITES_API_URL"

// NewClient builds a Sprites client, honoring KANDEV_SPRITES_API_URL when set.
func NewClient(token string, opts ...sprites.Option) *sprites.Client {
	if v := strings.TrimSpace(os.Getenv(apiURLEnv)); v != "" {
		opts = append(opts, sprites.WithBaseURL(v))
	}
	return sprites.New(token, opts...)
}
