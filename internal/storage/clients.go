package storage

import (
	"sync"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/redis/go-redis/v9"
	"github.com/redis/go-redis/v9/maintnotifications"
	"go.mattglei.ch/lcp/internal/secrets"
)

var (
	S3Client = sync.OnceValue(func() *s3.Client {
		secrets.EnsureLoaded()
		return s3.New(s3.Options{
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
	})
	RedisClient = sync.OnceValue(func() *redis.Client {
		secrets.EnsureLoaded()
		return redis.NewClient(&redis.Options{
			Addr:     secrets.ENV.RedisAddress,
			Password: secrets.ENV.RedisPassword,
			DB:       0,
			MaintNotificationsConfig: &maintnotifications.Config{
				Mode: maintnotifications.ModeDisabled,
			},
		})
	})
)
