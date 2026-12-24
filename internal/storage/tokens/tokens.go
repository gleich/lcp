package tokens

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"

	"go.mattglei.ch/lcp/internal/storage"
)

const (
	redisKey = "tokens"
	prefix   = "lcp_"
)

func hash(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

func New(name string) (string, error) {
	token := prefix + rand.Text()
	err := storage.RedisClient().HSet(context.Background(), redisKey, hash(token), name).Err()
	if err != nil {
		return "", fmt.Errorf("saving token %s in redis: %w", name, err)
	}
	return token, nil
}

func Valid(token string) (bool, error) {
	valid, err := storage.RedisClient().
		HExists(context.Background(), redisKey, hash(token)).
		Result()
	if err != nil {
		return false, fmt.Errorf("checking token in redis: %w", err)
	}
	return valid, nil
}

func List() (map[string]string, error) {
	tokens, err := storage.RedisClient().HGetAll(context.Background(), redisKey).Result()
	if err != nil {
		return nil, fmt.Errorf("listing tokens from redis: %w", err)
	}
	return tokens, nil
}

func Delete(hash string) error {
	deleted, err := storage.RedisClient().HDel(context.Background(), redisKey, hash).Result()
	if err != nil {
		return fmt.Errorf("deleting token from redis: %w", err)
	}
	if deleted == 0 {
		return fmt.Errorf("no token with hash %s", hash)
	}
	return nil
}
