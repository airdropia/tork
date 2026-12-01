//go:build !searchonly

package engine

import (
	"errors"

	"github.com/melqtx/tork/internal/config"
)

// downloadsDisabled is false in a normal build, which keeps every download
// path exactly as upstream ships it.
const downloadsDisabled = false

// ErrDownloadsDisabled is never returned by a normal build; it exists so the
// call sites compile with both tags.
var ErrDownloadsDisabled = errors.New("downloads are disabled in this search-only build")

// DownloadsDisabled reports whether this binary can download anything.
func DownloadsDisabled() bool { return downloadsDisabled }

// searchOnlyEngine is unused without the searchonly tag; it exists so engine.go
// type-checks in both builds.
func searchOnlyEngine(*config.Config) *Engine { return nil }
