//go:build searchonly

package engine

import (
	"errors"

	"github.com/anacrolix/torrent/metainfo"

	"github.com/melqtx/tork/internal/config"
)

// downloadsDisabled marks a build that only searches: no torrent client is
// created, so the binary opens no peer, DHT or tracker sockets and writes no
// content to disk.
const downloadsDisabled = true

// ErrDownloadsDisabled is returned by every download entry point in a
// search-only build.
var ErrDownloadsDisabled = errors.New("downloads are disabled in this search-only build")

// DownloadsDisabled reports whether this binary can download anything.
func DownloadsDisabled() bool { return downloadsDisabled }

// searchOnlyEngine is the client-less engine a search-only build runs instead
// of anacrolix/torrent. Every download entry point refuses before it can reach
// the missing client.
func searchOnlyEngine(cfg *config.Config) *Engine {
	return &Engine{
		cfg:    cfg,
		items:  make(map[metainfo.Hash]*item),
		direct: make(map[metainfo.Hash]*directItem),
	}
}
