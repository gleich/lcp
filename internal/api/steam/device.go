package steam

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"strconv"
	"strings"

	"go.mattglei.ch/lcp/internal/auth"
	"go.mattglei.ch/lcp/internal/storage"
	"go.mattglei.ch/lcp/internal/util"
	"go.mattglei.ch/lcp/pkg/lcp"
)

const (
	gamesKey   = "steam:games"
	devicesKey = "steam:devices"
)

func deviceEndpoint(w http.ResponseWriter, r *http.Request) {
	if !auth.IsAuthorized(logger, w, r) {
		return
	}

	appID, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || appID <= 0 {
		http.Error(w, "invalid app id", http.StatusBadRequest)
		return
	}

	var device lcp.SteamDevice
	err = json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&device)
	if err != nil {
		http.Error(w, "invalid json body", http.StatusBadRequest)
		return
	}
	if device.ID == "" {
		http.Error(w, "device id is required", http.StatusBadRequest)
		return
	}

	err = saveDevice(r.Context(), device)
	if err != nil {
		util.InternalServerError(w, err, logger, "failed to save device")
		return
	}
	err = saveGameDevice(r.Context(), appID, device.ID)
	if err != nil {
		util.InternalServerError(w, err, logger, "failed to save game device")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func saveDevice(ctx context.Context, device lcp.SteamDevice) error {
	data, err := json.Marshal(device)
	if err != nil {
		return fmt.Errorf("encoding device %s: %w", device.ID, err)
	}
	err = storage.RedisClient().HSet(ctx, devicesKey, device.ID, data).Err()
	if err != nil {
		return fmt.Errorf("saving device %s in redis: %w", device.ID, err)
	}
	return nil
}

func saveGameDevice(ctx context.Context, appID int, deviceID string) error {
	err := storage.RedisClient().HSet(ctx, gamesKey, strconv.Itoa(appID), deviceID).Err()
	if err != nil {
		return fmt.Errorf("saving device for game %d in redis: %w", appID, err)
	}
	return nil
}

// loadDevices sorts the devices by ID because redis doesn't guarantee an order for hashes, and a
// changing order would be seen as new data by the cache.
func loadDevices(ctx context.Context) ([]lcp.SteamDevice, error) {
	values, err := storage.RedisClient().HVals(ctx, devicesKey).Result()
	if err != nil {
		return nil, fmt.Errorf("loading devices from redis: %w", err)
	}

	devices := make([]lcp.SteamDevice, len(values))
	for i, value := range values {
		err = json.Unmarshal([]byte(value), &devices[i])
		if err != nil {
			return nil, fmt.Errorf("decoding device: %w", err)
		}
	}
	slices.SortFunc(devices, func(a, b lcp.SteamDevice) int {
		return strings.Compare(a.ID, b.ID)
	})
	return devices, nil
}

// loadGameDevices returns the ID of the last device used for each game, keyed by app ID.
func loadGameDevices(ctx context.Context) (map[string]string, error) {
	gameDevices, err := storage.RedisClient().HGetAll(ctx, gamesKey).Result()
	if err != nil {
		return nil, fmt.Errorf("loading game devices from redis: %w", err)
	}
	return gameDevices, nil
}
