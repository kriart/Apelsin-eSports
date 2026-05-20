package objectstorage

import (
	"context"
	"fmt"
	"io"
	"mime"
	"path/filepath"
	"strings"
)

type Storage interface {
	Save(context.Context, SaveInput) (StoredObject, error)
}

type SaveInput struct {
	Namespace   string
	Filename    string
	ContentType string
	Content     io.Reader
}

type StoredObject struct {
	Key string
	URL string
}

func NormalizeContentType(value string, fallbackFilename string) string {
	value = strings.TrimSpace(value)
	if value != "" {
		return value
	}
	if ext := strings.TrimSpace(filepath.Ext(fallbackFilename)); ext != "" {
		if guessed := mime.TypeByExtension(ext); guessed != "" {
			return guessed
		}
	}
	return "application/octet-stream"
}

func BuildObjectName(original string) string {
	original = strings.TrimSpace(original)
	ext := strings.ToLower(strings.TrimSpace(filepath.Ext(original)))
	if ext == "" {
		ext = ".bin"
	}
	return fmt.Sprintf("%s%s", randomToken(24), ext)
}
