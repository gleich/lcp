package garmin

import (
	"fmt"
	"net/http"
	"net/url"
	"sync"
	"time"

	"go.mattglei.ch/lcp/internal/api"
	"go.mattglei.ch/lcp/internal/secrets"
)

const baseURL = "https://personal.connectapi.garmin.com/"

var (
	bearerToken      string
	lastRefreshed    time.Time
	bearerTokenMutex sync.Mutex
)

func sendGarminRequest[T any](client *http.Client, path string) (T, error) {
	var zero T

	err := refreshToken(client)
	if err != nil {
		return zero, fmt.Errorf("refreshing token: %w", err)
	}

	return zero, nil
}

func refreshToken(client *http.Client) error {
	bearerTokenMutex.Lock()
	defer bearerTokenMutex.Unlock()
	if time.Since(lastRefreshed) < time.Hour {
		return nil
	}
	requestURL, err := url.JoinPath(
		baseURL,
		"personalapitoken-service/personal-api/personal-api-key/token",
	)
	if err != nil {
		return fmt.Errorf("joining path: %w", err)
	}
	req, err := http.NewRequest(http.MethodPost, requestURL, nil)
	if err != nil {
		return fmt.Errorf("creating request: %w", err)
	}
	req.Header.Add("Authorization", secrets.ENV.GarminRefreshToken)

	resp, err := api.Request(client, req, logger())
	if err != nil {
		return fmt.Errorf("requesting new token: %w", err)
	}

	bearerToken = string(resp)
	lastRefreshed = time.Now()
	return err
}
