package cache

import (
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/rs/zerolog"
	"go.mattglei.ch/lcp/internal/logging"
	"go.mattglei.ch/lcp/internal/secrets"
	"go.mattglei.ch/lcp/pkg/lcp"
)

type CacheInstance int

const (
	AppleMusic CacheInstance = iota
	Workouts
	GitHub
	Steam
	Garmin
)

func (i CacheInstance) String() string {
	switch i {
	case AppleMusic:
		return "applemusic"
	case Workouts:
		return "workouts"
	case GitHub:
		return "github"
	case Steam:
		return "steam"
	case Garmin:
		return "garmin"
	}
	return "unknown"
}

func (i CacheInstance) Logger() *zerolog.Logger {
	logger := logging.Logger.With().Str("cache", i.String()).Logger()
	return &logger
}

type Cache[T lcp.CacheData] struct {
	instance CacheInstance
	filePath string
	Logger   *zerolog.Logger

	Mutex   sync.RWMutex
	Data    T
	Updated time.Time
	// JSON response body for the current data. Empty if marshalling failed.
	body []byte

	// Diff function to to check to see if the cache should be updated because the data has changed
	Diff func(c *Cache[T], new, old T) (bool, error)

	// Custom JSON marshalling for the endpoint. Used to control what content actually gets returned
	// from the cache via the endpoint.
	MarshalResponse func(c *Cache[T]) ([]byte, error)

	connections      map[chan string]struct{}
	connectionsMutex sync.Mutex
}

func New[T lcp.CacheData](instance CacheInstance, data T, update bool) *Cache[T] {
	start := time.Now()
	cache := Cache[T]{
		instance: instance,
		Updated:  time.Now().UTC(),
		filePath: filepath.Join(
			secrets.ENV.CacheFolder,
			fmt.Sprintf("%s.json", instance.String()),
		),
		Logger:      instance.Logger(),
		connections: make(map[chan string]struct{}),
		MarshalResponse: func(c *Cache[T]) ([]byte, error) {
			data, err := json.Marshal(lcp.CacheResponse[T]{Data: c.Data, Updated: c.Updated})
			if err != nil {
				return []byte{}, fmt.Errorf("encoding json data: %w", err)
			}
			return data, nil
		},
		Diff: func(c *Cache[T], new, old T) (bool, error) {
			oldBin, err := json.Marshal(old)
			if err != nil {
				return false, fmt.Errorf("marshal old json: %w", err)
			}
			newBin, err := json.Marshal(new)
			if err != nil {
				return false, fmt.Errorf("marshal new json: %w", err)
			}
			var (
				newJSON = string(newBin)
				oldJSON = string(oldBin)
			)

			return oldJSON != newJSON && newJSON != "null" && strings.Trim(newJSON, " ") != "", nil
		},
	}
	cache.loadFromFile()
	if update {
		cache.Update(start, data)
	}
	return &cache
}

func (c *Cache[T]) Update(start time.Time, data T) {
	c.Mutex.RLock()
	changed, err := c.Diff(c, data, c.Data)
	if err != nil {
		c.Logger.Error().Err(err).Msg("checking for diff between old and new elements")
	}
	c.Mutex.RUnlock()
	if changed {
		c.Mutex.Lock()
		c.Data = data
		c.Updated = time.Now().UTC()
		c.refreshBody()
		c.Mutex.Unlock()

		c.persistToFile()
		c.Logger.Info().Dur("duration", time.Since(start)).Msg("updated")

		if len(c.connections) != 0 {
			start = time.Now()
			// broadcast update to connections
			c.Mutex.RLock()
			frame := string(c.body)
			c.Mutex.RUnlock()
			if frame == "" {
				return
			}

			c.connectionsMutex.Lock()
			for connection := range c.connections {
				select {
				case connection <- frame:
				default:
					delete(c.connections, connection)
					close(connection)
				}
			}
			c.connectionsMutex.Unlock()

			c.Logger.Info().
				Dur("duration", time.Since(start)).
				Int("connections", len(c.connections)).
				Msg("updated streams")
		}
	}

}

func UpdatePeriodically[T lcp.CacheData](
	cache *Cache[T],
	update func() (T, error),
	interval time.Duration,
) {
	for {
		time.Sleep(interval)
		start := time.Now()
		data, err := update()
		if err != nil {
			if !slices.ContainsFunc(
				ExpectedErrors,
				func(e error) bool { return errors.Is(err, e) },
			) {
				cache.Logger.Error().Err(err).Msg("updating failed")
			}
		} else {
			cache.Update(start, data)
		}
	}
}

// refreshBody marshals the current data into the saved response body. The caller must hold the write
// lock on Mutex.
func (c *Cache[T]) refreshBody() {
	body, err := c.MarshalResponse(c)
	if err != nil {
		c.Logger.Error().Err(err).Msg("failed to marshal response body")
		c.body = nil
		return
	}
	c.body = body
}
