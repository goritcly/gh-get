package mirror

import (
	"strings"

	"github.com/goritcly/gh-get/internal/config"
)

// URLs returns the ordered download sources for a raw GitHub URL:
// the configured mirror first (unless off/unset), then direct as fallback.
func URLs(cfg *config.Config, raw string) []string {
	var out []string
	if cfg.Mirror.Mode != "off" && cfg.Mirror.URL != "" {
		out = append(out, strings.ReplaceAll(cfg.Mirror.URL, "{url}", raw))
	}
	if len(out) == 0 || cfg.Mirror.Fallback != "none" {
		out = append(out, raw)
	}
	return out
}
