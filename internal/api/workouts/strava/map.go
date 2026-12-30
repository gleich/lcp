package strava

import (
	"bytes"
	"context"
	"crypto/sha256"
	"fmt"
	"image/png"
	"net/http"
	"net/url"
	"path"
	"slices"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"go.mattglei.ch/lcp/internal/api"
	"go.mattglei.ch/lcp/internal/secrets"
	"go.mattglei.ch/lcp/internal/storage"
	"go.mattglei.ch/lcp/internal/storage/images"
	"go.mattglei.ch/lcp/pkg/lcp"
)

const bucketName = "mapbox-maps"

func Map(id string, polyline string, dark bool) (*lcp.WorkoutMap, error) {
	data, err := fetchMap(polyline, dark)
	if err != nil {
		return nil, fmt.Errorf("fetching map failed: %w", err)
	}

	mapURL, err := uploadMap(id, data, dark)
	if err != nil {
		return nil, fmt.Errorf("uploading map failed: %w", err)
	}
	blurhash, err := images.BlurHash(mapURL, png.Decode, logger)
	if err != nil {
		return nil, fmt.Errorf("creating blurhash: %w", err)
	}
	return &lcp.WorkoutMap{URL: mapURL, Blurhash: blurhash}, nil
}

func fetchMap(polyline string, darkmode bool) ([]byte, error) {
	route, err := roundPolyline(polyline)
	if err != nil {
		return nil, fmt.Errorf("rounding polyline: %w", err)
	}

	var (
		lineColor = "0072e5"
		style     = "mattgleich/cg234xikg5fdiveazj8ukktj2"
	)
	if darkmode {
		lineColor = "2b95ff"
		style = "mattgleich/cfmhrknf5zzujjw7d6ozjlbb8"
	}

	var (
		lineWidth = 3.0
		width     = 462
		height    = 252
		params    = url.Values{
			"access_token": {secrets.ENV.MapboxAccessToken},
			"padding":      {"10,0,30,0"},
			"before_layer": {"overlay-anchor"},
			"attribution":  {"false"},
			"logo":         {"false"},
		}
		url = fmt.Sprintf(
			"https://api.mapbox.com/styles/v1/%s/static/path-%f+%s(%s)/auto/%dx%d@2x?%s",
			style,
			lineWidth,
			lineColor,
			url.QueryEscape(route),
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

// uploadMap includes a hash of the image in the key so that a changed map gets a new URL instead of
// being hidden behind the copy of the old one cached by cloudflare and browsers.
func uploadMap(id string, data []byte, darkmode bool) (string, error) {
	suffix := "light"
	if darkmode {
		suffix = "dark"
	}
	hash := sha256.Sum256(data)
	key := fmt.Sprintf("%s_%s_%x.png", id, suffix, hash[:8])
	_, err := storage.S3Client().PutObject(context.Background(), &s3.PutObjectInput{
		Bucket:        aws.String(bucketName),
		Key:           aws.String(key),
		Body:          bytes.NewReader(data),
		ContentLength: aws.Int64(int64(len(data))),
		ContentType:   aws.String("image/png"),
		CacheControl:  aws.String("public, max-age=31536000, immutable"),
	})
	if err != nil {
		return "", fmt.Errorf("uploading to s3: %w", err)
	}
	return fmt.Sprintf("https://s3.mattglei.ch/mapbox-maps/%s", key), nil
}

func RemoveOldMaps(workouts []lcp.Workout) error {
	var validKeys []string
	for _, workout := range workouts {
		for _, workoutMap := range []*lcp.WorkoutMap{workout.LightModeMap, workout.DarkModeMap} {
			if workoutMap != nil {
				validKeys = append(validKeys, path.Base(workoutMap.URL))
			}
		}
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
