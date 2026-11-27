package sprites

import (
	"errors"
	"net/url"
	"strings"

	sprites "github.com/superfly/sprites-go"
)

// ProfileConfigKeyAPIURL is the executor profile config key for the Sprites API base URL.
const ProfileConfigKeyAPIURL = "sprites_api_url"

// ErrInvalidAPIURL reports a Sprites API URL that is not an absolute http(s) URL.
var ErrInvalidAPIURL = errors.New("sprites API URL must be an absolute http or https URL")

// ValidateAPIURL accepts an empty value (SDK default) or an absolute http(s) URL with a host.
func ValidateAPIURL(raw string) error {
	v := strings.TrimSpace(raw)
	if v == "" {
		return nil
	}
	u, err := url.Parse(v)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return ErrInvalidAPIURL
	}
	return nil
}

// NewClient builds a Sprites client. An empty apiURL uses the SDK default endpoint.
func NewClient(token, apiURL string, opts ...sprites.Option) *sprites.Client {
	if v := strings.TrimSpace(apiURL); v != "" {
		opts = append(opts, sprites.WithBaseURL(v))
	}
	return sprites.New(token, opts...)
}
