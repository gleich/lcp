package garmin

import (
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"go.mattglei.ch/lcp/internal/api"
	"go.mattglei.ch/lcp/internal/secrets"
)

const baseURL = "https://personal.connectapi.garmin.com"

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

	req, err := http.NewRequest(
		http.MethodGet,
		fmt.Sprintf("%s/%s", baseURL, strings.TrimLeft(path, "/")),
		nil,
	)
	if err != nil {
		return zero, fmt.Errorf("creating request: %w", err)
	}
	bearerTokenMutex.Lock()
	req.Header.Add("authorization", fmt.Sprintf("Bearer %s", bearerToken))
	bearerTokenMutex.Unlock()

	resp, err := api.RequestJSON[T](client, req, logger())
	if err != nil {
		return zero, fmt.Errorf("making garmin API request: %w", err)
	}
	return resp, nil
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
	req.Header.Add("authorization", secrets.ENV.GarminRefreshToken)

	resp, err := api.Request(client, req, logger())
	if err != nil {
		return fmt.Errorf("requesting new token: %w", err)
	}

	bearerToken = string(resp)
	lastRefreshed = time.Now()
	return err
}
