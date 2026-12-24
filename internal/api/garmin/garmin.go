package garmin

import (
	"fmt"
	"net/http"

	"go.mattglei.ch/lcp/internal/cache"
)

const cacheInstance = cache.Garmin

var logger = cacheInstance.Logger()

func Setup(mux *http.ServeMux) {
	err := refreshToken()
	if err != nil {
		logger.Error().Err(err).Msg("refreshing token failed")
	}

	stepData, err := fetchSteps()
	if err != nil {
		logger.Error().Err(err).Msg("fetching steps failed")
	}
	fmt.Println(stepData)
}
