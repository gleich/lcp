package storage

import (
	"github.com/redis/go-redis/v9"
	"github.com/redis/go-redis/v9/maintnotifications"
	"go.mattglei.ch/lcp/internal/secrets"
)

func RedisClient() *redis.Client {
	secrets.EnsureLoaded()
	return redis.NewClient(&redis.Options{
		Addr: secrets.ENV.RedisAddress,
		DB:   0,
		MaintNotificationsConfig: &maintnotifications.Config{
			Mode: maintnotifications.ModeDisabled,
		},
	})
}
