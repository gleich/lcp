package main

import (
	"fmt"
	"net/http"
	"os"
	"sync"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/redis/go-redis/v9"
	"github.com/redis/go-redis/v9/maintnotifications"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
	"go.mattglei.ch/lcp/internal/api"
	"go.mattglei.ch/lcp/internal/api/applemusic"
	"go.mattglei.ch/lcp/internal/api/github"
	"go.mattglei.ch/lcp/internal/api/steam"
	"go.mattglei.ch/lcp/internal/api/workouts"
	"go.mattglei.ch/lcp/internal/cache"
	"go.mattglei.ch/lcp/internal/middleware"
	"go.mattglei.ch/lcp/internal/secrets"
)

func main() {
	start := time.Now()
	secrets.Load()
	if secrets.ENV.StructuredLogging {
		log.Logger = log.Output(logfmtWriter())
	} else {
		ny, err := time.LoadLocation("America/New_York")
		if err != nil {
			log.Fatal().Err(err).Msg("failed to load new york timezone")
		}
		log.Logger = log.Output(zerolog.ConsoleWriter{
			Out:          os.Stderr,
			TimeFormat:   "01/02 03:04:05 PM MST",
			TimeLocation: ny,
		})
	}

	log.Info().Dur("duration", time.Since(start)).Msg("booted")

	var (
		client   = api.IPV4OnlyClient()
		s3Client = s3.New(s3.Options{
			Region:       "us-east-1",
			BaseEndpoint: aws.String(secrets.ENV.S3Endpoint),
			Credentials: credentials.NewStaticCredentialsProvider(
				secrets.ENV.S3AccessKeyID,
				secrets.ENV.S3SecretKey,
				"",
			),
			UsePathStyle:               true,
			RequestChecksumCalculation: aws.RequestChecksumCalculationWhenRequired,
			ResponseChecksumValidation: aws.ResponseChecksumValidationWhenRequired,
		})
		mux = http.NewServeMux()
		rdb = redis.NewClient(&redis.Options{
			Addr: secrets.ENV.RedisAddress,
			DB:   0,
			MaintNotificationsConfig: &maintnotifications.Config{
				Mode: maintnotifications.ModeDisabled,
			},
		})
	)

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "https://mattglei.ch/writing/lcp", http.StatusPermanentRedirect)
	})

	setups := map[cache.CacheInstance]func(){
		cache.Workouts:   func() { workouts.Setup(mux, client, s3Client, rdb) },
		cache.GitHub:     func() { github.Setup(mux) },
		cache.Steam:      func() { steam.Setup(mux, client, rdb) },
		cache.AppleMusic: func() { applemusic.Setup(mux, client, rdb) },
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

// logfmtWriter renders logs as logfmt (key=value pairs) for structured logging
// consumers like Loki and Grafana. zerolog's field writer already emits the
// contextual fields as logfmt, so only the timestamp, level, and message parts
// need to be keyed.
func logfmtWriter() zerolog.ConsoleWriter {
	return zerolog.ConsoleWriter{
		Out:     os.Stderr,
		NoColor: true,
		PartsOrder: []string{
			zerolog.TimestampFieldName,
			zerolog.LevelFieldName,
			zerolog.MessageFieldName,
		},
		FormatTimestamp: func(i any) string { return fmt.Sprintf("time=%v", i) },
		FormatLevel:     func(i any) string { return fmt.Sprintf("level=%v", i) },
		FormatMessage: func(i any) string {
			if i == nil {
				return ""
			}
			return fmt.Sprintf("msg=%q", i)
		},
	}
}
