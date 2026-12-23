package main

import (
	"net/http"
	"sync"
	"time"

	"github.com/rs/zerolog/log"
	"go.mattglei.ch/lcp/internal/api"
	"go.mattglei.ch/lcp/internal/api/applemusic"
	"go.mattglei.ch/lcp/internal/api/github"
	"go.mattglei.ch/lcp/internal/api/steam"
	"go.mattglei.ch/lcp/internal/api/workouts"
	"go.mattglei.ch/lcp/internal/cache"
	"go.mattglei.ch/lcp/internal/logging"
	"go.mattglei.ch/lcp/internal/middleware"
	"go.mattglei.ch/lcp/internal/secrets"
	"go.mattglei.ch/lcp/internal/storage"
)

func main() {
	start := time.Now()
	secrets.Load()
	logging.Configure(secrets.ENV.StructuredLogging)
	log.Info().Msg("booted")

	var (
		s3Client    = storage.S3Client()
		redisClient = storage.RedisClient()
		client      = api.IPV4OnlyClient()
		mux         = http.NewServeMux()
	)

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "https://mattglei.ch/writing/lcp", http.StatusPermanentRedirect)
	})

	setups := map[cache.CacheInstance]func(){
		cache.Workouts:   func() { workouts.Setup(mux, client, s3Client, redisClient) },
		cache.GitHub:     func() { github.Setup(mux) },
		cache.Steam:      func() { steam.Setup(mux, client, redisClient) },
		cache.AppleMusic: func() { applemusic.Setup(mux, client, redisClient) },
	}
	var wg sync.WaitGroup
	for cacheInstance, setup := range setups {
		wg.Go(func() {
			start := time.Now()
			logger := cacheInstance.Logger()
			logger.Info().Msg("setting up")
			setup()
			logger.Info().Dur("duration", time.Since(start)).Msg("setup")
		})
	}
	wg.Wait()

	log.Info().Dur("duration", time.Since(start)).Msg("starting server")
	server := &http.Server{
		Addr:         ":8000",
		Handler:      middleware.Log(mux),
		ReadTimeout:  20 * time.Second,
		WriteTimeout: 20 * time.Second,
		IdleTimeout:  60 * time.Second,
	}
	err := server.ListenAndServe()
	if err != nil {
		log.Fatal().Err(err).Msg("failed to start router")
	}
}
