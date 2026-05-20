package objectstorage

import (
	"context"
	"os"
	"path/filepath"
	"strings"
)

func NewFromEnv(ctx context.Context) (Storage, error) {
	driver := strings.ToLower(strings.TrimSpace(os.Getenv("STORAGE_DRIVER")))
	if driver == "s3" {
		return NewS3(ctx, S3Config{
			AccessKeyID:     os.Getenv("AWS_ACCESS_KEY_ID"),
			SecretAccessKey: os.Getenv("AWS_SECRET_ACCESS_KEY"),
			Region:          fallback(strings.TrimSpace(os.Getenv("AWS_REGION")), "ru-central1"),
			Endpoint:        fallback(strings.TrimSpace(os.Getenv("S3_ENDPOINT")), "https://storage.yandexcloud.net"),
			Bucket:          strings.TrimSpace(os.Getenv("S3_BUCKET")),
			PublicBaseURL:   fallback(strings.TrimSpace(os.Getenv("S3_PUBLIC_BASE_URL")), "https://storage.yandexcloud.net/"+strings.TrimSpace(os.Getenv("S3_BUCKET"))),
		})
	}

	return NewLocal(filepath.Join("public", "uploads"), "/uploads"), nil
}

func fallback(value, fallbackValue string) string {
	if strings.TrimSpace(value) == "" {
		return fallbackValue
	}
	return value
}
