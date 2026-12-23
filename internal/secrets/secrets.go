package secrets

import (
	"errors"
	"io/fs"

	"github.com/caarlos0/env/v11"
	"github.com/joho/godotenv"
	"github.com/rs/zerolog/log"
)

var (
	ENV    Secrets
	loaded bool
)

type Secrets struct {
	StructuredLogging bool   `env:"STRUCTURED_LOGGING"`
	ValidTokens       string `env:"VALID_TOKENS"`
	CacheFolder       string `env:"CACHE_FOLDER"`

	// strava
	StravaClientID       string `env:"STRAVA_CLIENT_ID"`
	StravaClientSecret   string `env:"STRAVA_CLIENT_SECRET"`
	StravaOAuthCode      string `env:"STRAVA_OAUTH_CODE"`
	StravaRefreshToken   string `env:"STRAVA_REFRESH_TOKEN"`
	StravaSubscriptionID int64  `env:"STRAVA_SUBSCRIPTION_ID"`
	StravaVerifyToken    string `env:"STRAVA_VERIFY_TOKEN"`
	MapboxAccessToken    string `env:"MAPBOX_ACCESS_TOKEN"`

	// hevy
	HevyAccessToken string `env:"HEVY_ACCESS_TOKEN"`

	// opencagedata
	OpenCageDataKey string `env:"OPEN_CAGE_DATA_KEY"`

	// garmin
	GarminRefreshToken string `env:"GARMIN_REFRESH_TOKEN"`

	// steam
	SteamKey string `env:"STEAM_KEY"`
	SteamID  string `env:"STEAM_ID"`

	// github
	GitHubAccessToken string `env:"GITHUB_ACCESS_TOKEN"`

	// apple music
	AppleMusicAppToken  string `env:"APPLE_MUSIC_APP_TOKEN"`
	AppleMusicUserToken string `env:"APPLE_MUSIC_USER_TOKEN"`

	// s3 (rustfs)
	S3Endpoint    string `env:"S3_ENDPOINT"`
	S3AccessKeyID string `env:"S3_ACCESS_KEY_ID"`
	S3SecretKey   string `env:"S3_SECRET_KEY"`

	// redis
	RedisAddress string `env:"REDIS_ADDRESS"`
}

func Load() {
	err := godotenv.Load()
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		log.Fatal().Err(err).Msg("loading .env file failed")
	}

	secrets, err := env.ParseAsWithOptions[Secrets](env.Options{RequiredIfNoDef: true})
	if err != nil {
		log.Fatal().Err(err).Msg("parsing required env vars failed")
	}
	ENV = secrets
	loaded = true
}

func EnsureLoaded() {
	if !loaded {
		log.Fatal().Msg("secrets need to be loaded before this point")
	}
}
