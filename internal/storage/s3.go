package storage

import (
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"go.mattglei.ch/lcp/internal/secrets"
)

func S3Client() *s3.Client {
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
}
