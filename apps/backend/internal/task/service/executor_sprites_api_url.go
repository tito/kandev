package service

import (
	"fmt"

	spritesutil "github.com/kandev/kandev/internal/sprites"
)

// validateProfileConfig rejects profile config values that fail key-specific validation.
func validateProfileConfig(config map[string]string) error {
	if err := validateOfflineBudgetConfig(config); err != nil {
		return err
	}
	if err := spritesutil.ValidateAPIURL(config[spritesutil.ProfileConfigKeyAPIURL]); err != nil {
		return fmt.Errorf("%w: %w", ErrInvalidExecutorConfig, err)
	}
	return nil
}
