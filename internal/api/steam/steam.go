package steam

import (
	"net/http"
	"time"

	"go.mattglei.ch/lcp/internal/cache"
)

const cacheInstance = cache.Steam

var logger = cacheInstance.Logger()

func Setup(mux *http.ServeMux) {
	games, err := recentGames()
	if err != nil {
		logger.Error().Err(err).Msg("initial fetch of steam games failed")
	}

	steamCache := cache.New(cacheInstance, games, err == nil)
	steamCache.Endpoints(mux)
	go cache.UpdatePeriodically(steamCache, recentGames, 10*time.Minute)
}
