package strava

import (
	"bytes"
	"context"
	"fmt"
	"net/http"
	"net/url"
	"slices"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"go.mattglei.ch/lcp/internal/api"
	"go.mattglei.ch/lcp/internal/secrets"
	"go.mattglei.ch/lcp/internal/storage"
	"go.mattglei.ch/lcp/pkg/lcp"
)

const bucketName = "mapbox-maps"

func FetchMap(polyline string) ([]byte, error) {
	var (
		lineWidth = 2.0
		lineColor = "000"
		width     = 462
		height    = 252
		style     = "mattgleich/clxxsfdfm002401qj7jcxh47e"
		params    = url.Values{
			"access_token": {secrets.ENV.MapboxAccessToken},
			"padding":      {"10,0,30,0"},
			"attribution":  {"false"},
			"logo":         {"false"},
		}
		url = fmt.Sprintf(
			"https://api.mapbox.com/styles/v1/%s/static/path-%f+%s(%s)/auto/%dx%d@2x?%s",
			style,
			lineWidth,
			lineColor,
			url.QueryEscape(polyline),
			width,
			height,
			params.Encode(),
		)
	)

	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("creating request (url: %s): %w", url, err)
	}

	b, err := api.Request(req, logger)
	if err != nil {
		return nil, fmt.Errorf("sending request: %w", err)
	}

	return b, nil
}

func UploadMap(id string, data []byte) error {
	s3Client := storage.S3Client()
	_, err := s3Client.PutObject(context.Background(), &s3.PutObjectInput{
		Bucket:        aws.String(bucketName),
		Key:           aws.String(fmt.Sprintf("%s.png", id)),
		Body:          bytes.NewReader(data),
		ContentLength: aws.Int64(int64(len(data))),
		ContentType:   aws.String("image/png"),
	})
	if err != nil {
		return fmt.Errorf("uploading to s3: %w", err)
	}
	return nil
}

func RemoveOldMaps(workouts []lcp.Workout) error {
	var validKeys []string
	for _, activity := range workouts {
		validKeys = append(validKeys, fmt.Sprintf("%s.png", activity.ID))
	}

	s3client := storage.S3Client()
	paginator := s3.NewListObjectsV2Paginator(s3client, &s3.ListObjectsV2Input{
		Bucket: aws.String(bucketName),
	})
	for paginator.HasMorePages() {
		page, err := paginator.NextPage(context.Background())
		if err != nil {
			return fmt.Errorf("loading s3 objects: %w", err)
		}
		for _, object := range page.Contents {
			key := aws.ToString(object.Key)
			if slices.Contains(validKeys, key) {
				continue
			}
			_, err := s3client.DeleteObject(context.Background(), &s3.DeleteObjectInput{
				Bucket: aws.String(bucketName),
				Key:    aws.String(key),
			})
			if err != nil {
				return fmt.Errorf("removing s3 object: %w", err)
			}
		}
	}
	return nil
}
