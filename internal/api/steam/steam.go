package steam

import (
	"context"
	"net/http"
	"time"

	"go.mattglei.ch/lcp/internal/cache"
	"go.mattglei.ch/lcp/pkg/lcp"
)

const cacheInstance = cache.Steam

var logger = cacheInstance.Logger()

func update() (lcp.SteamCacheResponse, error) {
	games, err := recentGames()
	if err != nil {
		return lcp.SteamCacheResponse{}, err
	}
	devices, err := loadDevices(context.Background())
	if err != nil {
		return lcp.SteamCacheResponse{}, err
	}
	return lcp.SteamCacheResponse{Devices: devices, RecentGames: games}, nil
}

func Setup(mux *http.ServeMux) {
	data, err := update()
	if err != nil {
		logger.Error().Err(err).Msg("initial fetch of steam cache data failed")
	}

	steamCache := cache.New(cacheInstance, data, err == nil)
	steamCache.Endpoints(mux)
	mux.HandleFunc("POST /steam/device/{id}", deviceEndpoint)
	go cache.UpdatePeriodically(steamCache, update, 10*time.Minute)
}
