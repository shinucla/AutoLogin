//go:build !windows

package coordrec

import (
	"errors"

	"github.com/shin/autologin/internal/config"
)

func runPlatform(*config.Config, string, int, int, int) error {
	return errors.New("coordinate recording requires Windows; build with: make windows")
}
