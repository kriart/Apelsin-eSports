package objectstorage

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

type LocalStorage struct {
	rootDir   string
	publicURL string
}

func NewLocal(rootDir, publicURL string) *LocalStorage {
	return &LocalStorage{
		rootDir:   rootDir,
		publicURL: strings.TrimRight(publicURL, "/"),
	}
}

func (s *LocalStorage) Save(_ context.Context, input SaveInput) (StoredObject, error) {
	key := filepath.ToSlash(filepath.Join(strings.TrimSpace(input.Namespace), BuildObjectName(input.Filename)))
	targetPath := filepath.Join(s.rootDir, filepath.FromSlash(key))
	if err := os.MkdirAll(filepath.Dir(targetPath), 0o755); err != nil {
		return StoredObject{}, fmt.Errorf("create upload directory: %w", err)
	}

	file, err := os.Create(targetPath)
	if err != nil {
		return StoredObject{}, fmt.Errorf("create upload file: %w", err)
	}
	defer file.Close()

	if _, err := io.Copy(file, input.Content); err != nil {
		return StoredObject{}, fmt.Errorf("write upload file: %w", err)
	}

	return StoredObject{
		Key: key,
		URL: s.publicURL + "/" + filepath.ToSlash(key),
	}, nil
}
