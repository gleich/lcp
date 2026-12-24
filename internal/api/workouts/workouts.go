package workouts

import (
	"net/http"

	"go.mattglei.ch/lcp/internal/api/workouts/strava"
	"go.mattglei.ch/lcp/internal/cache"
)

const cacheInstance = cache.Workouts

var logger = cacheInstance.Logger()

func Setup(mux *http.ServeMux) {
	activities, err := fetch()
	if err != nil {
		logger.Error().
			Err(err).
			Msg("failed to load initial data for workouts cache; not updating")
	}
	workoutsCache := cache.New(cacheInstance, activities, err == nil)

	workoutsCache.Endpoints(mux)
	mux.HandleFunc("POST /strava/event", strava.EventRoute(workoutsCache, fetch))
	mux.HandleFunc("GET /strava/event", strava.ChallengeRoute)
}
