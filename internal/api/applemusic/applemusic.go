package applemusic

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"go.mattglei.ch/lcp/internal/cache"
	"go.mattglei.ch/lcp/pkg/lcp"
)

const cacheInstance = cache.AppleMusic

var logger = cacheInstance.Logger()

func update() (lcp.AppleMusicCache, error) {
	recentlyPlayed, err := fetchRecentlyPlayed()
	if err != nil {
		return lcp.AppleMusicCache{}, err
	}

	appleMusicPlaylists := []lcp.AppleMusicPlaylist{}
	for _, playlist := range playlists {
		playlistData, err := fetchPlaylist(playlist)
		if err != nil {
			return lcp.AppleMusicCache{}, err
		}
		appleMusicPlaylists = append(appleMusicPlaylists, playlistData)
	}

	return lcp.AppleMusicCache{
		RecentlyPlayed: recentlyPlayed,
		Playlists:      appleMusicPlaylists,
	}, nil
}

func Setup(mux *http.ServeMux) {
	err := blacklist.Refresh()
	if err != nil {
		logger.Error().Err(err).Msg("initial fetch of applemusic blacklist data failed")
	}

	data, err := update()
	if err != nil {
		logger.Error().Err(err).Msg("initial fetch of applemusic cache data failed")
	}

	applemusicCache := cache.New(cacheInstance, data, err == nil)
	applemusicCache.MarshalResponse = marshalResponse
	applemusicCache.Diff = diff
	applemusicCache.Endpoints(mux)
	mux.HandleFunc("GET /applemusic/playlists/{id}", playlistEndpoint(applemusicCache))
	go cache.UpdatePeriodically(applemusicCache, update, 10*time.Second)
	go blacklist.UpdatePeriodically(10 * time.Minute)
}

func marshalResponse(
	c *cache.Cache[lcp.AppleMusicCache],
) ([]byte, error) {
	response := lcp.CacheResponse[lcp.AppleMusicCacheResponse]{Updated: c.Updated}
	response.Data.RecentlyPlayed = c.Data.RecentlyPlayed
	for _, p := range c.Data.Playlists {
		firstFourTracks := []lcp.AppleMusicSong{}
		for _, track := range p.Tracks {
			if len(firstFourTracks) < 4 {
				firstFourTracks = append(firstFourTracks, track)
			}
		}
		response.Data.PlaylistSummaries = append(
			response.Data.PlaylistSummaries,
			lcp.AppleMusicPlaylistSummary{
				Name:            p.Name,
				ID:              p.ID,
				TrackCount:      len(p.Tracks),
				FirstFourTracks: firstFourTracks,
			},
		)
	}

	data, err := json.Marshal(response)
	if err != nil {
		return []byte{}, fmt.Errorf("encoding json data: %w", err)
	}
	return data, nil
}
