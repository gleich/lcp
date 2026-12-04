package workouts

import (
	"net/http"

	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/redis/go-redis/v9"
	"go.mattglei.ch/lcp/internal/api/workouts/strava"
	"go.mattglei.ch/lcp/internal/cache"
)

const cacheInstance = cache.Workouts

var logger = cacheInstance.LazyLogger()

func Setup(mux *http.ServeMux, client *http.Client, s3Client *s3.Client, rdb *redis.Client) {
	activities, err := fetch(client, s3Client, rdb)
	if err != nil {
		logger().Error().
			Err(err).
			Msg("failed to load initial data for workouts cache; not updating")
	}
	workoutsCache := cache.New(cacheInstance, activities, err == nil)

	workoutsCache.Endpoints(mux)
	mux.HandleFunc(
		"POST /strava/event",
		strava.EventRoute(client, workoutsCache, s3Client, rdb, fetch),
	)
	mux.HandleFunc("GET /strava/event", strava.ChallengeRoute)
}
