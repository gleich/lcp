package garmin

import (
	"fmt"
	"net/http"

	"go.mattglei.ch/lcp/internal/cache"
)

const cacheInstance = cache.Garmin

var logger = cacheInstance.LazyLogger()

func Setup(mux *http.ServeMux, client *http.Client) {
	err := refreshToken(client)
	if err != nil {
		logger().Error().Err(err).Msg("refreshing token failed")
	}

	stepData, err := fetchSteps(client)
	if err != nil {
		logger().Error().Err(err).Msg("fetching steps failed")
	}
	fmt.Println(stepData)
}
