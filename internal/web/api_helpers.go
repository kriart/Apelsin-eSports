package web

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"

	"apelsin-esports/internal/apperrors"
)

type apiErrorResponse struct {
	Error apiErrorBody `json:"error"`
}

type apiErrorBody struct {
	Code    string            `json:"code"`
	Message string            `json:"message"`
	Fields  map[string]string `json:"fields,omitempty"`
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	writeJSONWithRequest(w, nil, status, payload)
}

func writeJSONWithRequest(w http.ResponseWriter, r *http.Request, status int, payload any) {
	body, err := json.Marshal(payload)
	if err != nil {
		http.Error(w, "failed to encode json", http.StatusInternalServerError)
		return
	}
	body = append(body, '\n')
	if applyConditionalCaching(w, r, body, "no-cache") {
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_, _ = bytes.NewBuffer(body).WriteTo(w)
}

func writeAPIError(w http.ResponseWriter, err error) {
	switch typed := err.(type) {
	case *apperrors.ValidationError:
		writeJSON(w, http.StatusBadRequest, apiErrorResponse{
			Error: apiErrorBody{Code: "bad_request", Message: typed.Error(), Fields: typed.Fields},
		})
	default:
		switch {
		case apperrors.IsNotFound(err):
			writeJSON(w, http.StatusNotFound, apiErrorResponse{Error: apiErrorBody{Code: "not_found", Message: err.Error()}})
		case apperrors.IsConflict(err):
			writeJSON(w, http.StatusConflict, apiErrorResponse{Error: apiErrorBody{Code: "conflict", Message: err.Error()}})
		case apperrors.IsValidation(err):
			validation := err.(*apperrors.ValidationError)
			writeJSON(w, http.StatusBadRequest, apiErrorResponse{
				Error: apiErrorBody{Code: "bad_request", Message: validation.Error(), Fields: validation.Fields},
			})
		default:
			writeJSON(w, http.StatusInternalServerError, apiErrorResponse{
				Error: apiErrorBody{Code: "internal_error", Message: err.Error()},
			})
		}
	}
}

func parsePositiveInt(value string, fallback int) int {
	if value == "" {
		return fallback
	}
	parsed, err := strconv.Atoi(value)
	if err != nil || parsed <= 0 {
		return fallback
	}
	return parsed
}

func clampPerPage(value int) int {
	switch {
	case value <= 0:
		return 10
	case value > 50:
		return 50
	default:
		return value
	}
}

func writePaginationLinks(w http.ResponseWriter, r *http.Request, page int, perPage int, totalPages int) {
	if totalPages <= 1 {
		return
	}

	query := r.URL.Query()
	links := make([]string, 0, 2)
	if page > 1 {
		links = append(links, buildLink(r.URL.Path, query, page-1, perPage, "prev"))
	}
	if page < totalPages {
		links = append(links, buildLink(r.URL.Path, query, page+1, perPage, "next"))
	}
	if len(links) > 0 {
		w.Header().Set("Link", joinLinks(links))
	}
}

func buildLink(path string, query url.Values, page int, perPage int, rel string) string {
	cloned := url.Values{}
	for key, values := range query {
		for _, value := range values {
			cloned.Add(key, value)
		}
	}
	cloned.Set("page", strconv.Itoa(page))
	cloned.Set("per_page", strconv.Itoa(perPage))
	return "<" + path + "?" + cloned.Encode() + `>; rel="` + rel + `"`
}

func joinLinks(values []string) string {
	result := ""
	for index, value := range values {
		if index > 0 {
			result += ", "
		}
		result += value
	}
	return result
}

func chooseString(value *string, fallback string) string {
	if value == nil {
		return fallback
	}
	return *value
}

func chooseBool(value *bool, fallback bool) bool {
	if value == nil {
		return fallback
	}
	return *value
}

func chooseInt(value *int, fallback int) int {
	if value == nil {
		return fallback
	}
	return *value
}

func anyToString(value any) string {
	if value == nil {
		return ""
	}
	return fmt.Sprint(value)
}
