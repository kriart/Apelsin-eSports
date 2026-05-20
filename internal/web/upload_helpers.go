package web

import (
	"fmt"
	"mime/multipart"
	"net/http"
	"strings"

	"apelsin-esports/internal/storage/objectstorage"
)

const maxUploadMemory = 16 << 20

func (s *Site) parseMultipartOrForm(w http.ResponseWriter, r *http.Request, resourceLabel string) bool {
	contentType := strings.ToLower(strings.TrimSpace(r.Header.Get("Content-Type")))
	if strings.HasPrefix(contentType, "multipart/form-data") {
		if err := r.ParseMultipartForm(maxUploadMemory); err != nil {
			s.renderErrorPage(w, r, http.StatusBadRequest, "Некорректные данные", fmt.Sprintf("Не удалось разобрать форму %s.", resourceLabel))
			return false
		}
		return true
	}
	if err := r.ParseForm(); err != nil {
		s.renderErrorPage(w, r, http.StatusBadRequest, "Некорректные данные", fmt.Sprintf("Не удалось разобрать форму %s.", resourceLabel))
		return false
	}
	return true
}

func (s *Site) uploadFormFile(r *http.Request, fieldName, namespace string) (string, error) {
	if s.storage == nil || r.MultipartForm == nil || r.MultipartForm.File == nil {
		return "", nil
	}

	file, header, err := r.FormFile(fieldName)
	if err == http.ErrMissingFile {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("read form file: %w", err)
	}
	defer file.Close()

	object, err := s.storage.Save(r.Context(), objectstorage.SaveInput{
		Namespace:   namespace,
		Filename:    header.Filename,
		ContentType: detectContentType(header),
		Content:     file,
	})
	if err != nil {
		return "", err
	}
	return object.URL, nil
}

func detectContentType(header *multipart.FileHeader) string {
	if header == nil {
		return ""
	}
	return header.Header.Get("Content-Type")
}
