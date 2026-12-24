package applemusic

import (
	"fmt"
	"slices"
	"strings"
	"sync"
	"time"

	"go.mattglei.ch/lcp/pkg/lcp"
)

var blacklist blacklistCache

type blacklistCache struct {
	Mutex           sync.RWMutex
	Songs           []lcp.AppleMusicSong
	ReplacementPool []lcp.AppleMusicSong
}

// Contains reports if a song is blacklisted. Library and catalog versions of
// the same track can carry different IDs, so fall back to track and artist.
// Callers must hold the read lock.
func (b *blacklistCache) Contains(song lcp.AppleMusicSong) bool {
	return slices.ContainsFunc(b.Songs, func(s lcp.AppleMusicSong) bool {
		return s.ID == song.ID || songIdentity(s) == songIdentity(song)
	})
}

func songIdentity(s lcp.AppleMusicSong) string {
	return strings.ToLower(s.Track) + "|" + strings.ToLower(s.Artist)
}

func (b *blacklistCache) Refresh() error {
	const replacementPool = "p.PkxVvRoH2zv9xE8" // sleep sounds
	pool, err := fetchPlaylistTracks(replacementPool)
	if err != nil {
		return fmt.Errorf("fetching replacement pool: %w", err)
	}
	if len(pool) == 0 {
		logger.Warn().Msg("replacement pool is empty; blacklisted songs will be dropped")
	}

	playlists := []string{
		"p.PkxVxXei2zv9xE8", // ttmwf
	}
	var songs []lcp.AppleMusicSong
	for _, id := range playlists {
		playlistSongs, err := fetchPlaylistTracks(id)
		if err != nil {
			return fmt.Errorf("fetching blacklist playlist %s: %w", id, err)
		}
		songs = append(songs, playlistSongs...)
	}

	b.Mutex.Lock()
	defer b.Mutex.Unlock()
	b.ReplacementPool = pool
	b.Songs = songs
	return nil
}

func (b *blacklistCache) UpdatePeriodically(interval time.Duration) {
	for {
		time.Sleep(interval)
		err := b.Refresh()
		if err != nil {
			logger.Error().Err(err).Msg("updating blacklist failed")
		}
	}
}
