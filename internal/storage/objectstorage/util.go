package objectstorage

import (
	"crypto/rand"
	"encoding/hex"
)

func randomToken(size int) string {
	if size <= 0 {
		size = 16
	}
	buf := make([]byte, size)
	if _, err := rand.Read(buf); err != nil {
		return "upload-fallback"
	}
	return hex.EncodeToString(buf)
}
