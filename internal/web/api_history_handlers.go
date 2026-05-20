package web

import (
	"encoding/json"
	"net/http"

	"apelsin-esports/internal/domain"
	"apelsin-esports/internal/history"
)

type createHistoryRequest struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	EventYear   string `json:"eventYear"`
}

type updateHistoryRequest struct {
	Title       *string `json:"title"`
	Description *string `json:"description"`
	EventYear   *string `json:"eventYear"`
}

// handleAPIHistoryList godoc
// @Summary List history events
// @Tags History
// @Produce json
// @Param page query int false "Page" default(1)
// @Param per_page query int false "Items per page" default(10)
// @Success 200 {object} APIPaginatedHistoryResponseDoc
// @Failure 500 {object} APIErrorResponseDoc
// @Router /api/history [get]
func (s *Site) handleAPIHistoryList(w http.ResponseWriter, r *http.Request) {
	page := parsePositiveInt(r.URL.Query().Get("page"), 1)
	perPage := clampPerPage(parsePositiveInt(r.URL.Query().Get("per_page"), 10))

	result, err := s.history.ListPage(r.Context(), history.ListOptions{Page: page, PerPage: perPage})
	if err != nil {
		writeAPIError(w, err)
		return
	}

	writePaginationLinks(w, r, result.Page, result.PerPage, result.TotalPages)
	writeJSONWithRequest(w, r, http.StatusOK, paginatedResponse[domain.HistoryEvent]{
		Data: result.Items,
		Meta: paginationMeta{
			Page:       result.Page,
			PerPage:    result.PerPage,
			Total:      result.Total,
			TotalPages: result.TotalPages,
		},
	})
}

// handleAPIHistoryDetail godoc
// @Summary Get history event
// @Tags History
// @Produce json
// @Param id path int true "History event ID"
// @Success 200 {object} APIHistoryResponseDoc
// @Failure 400 {object} APIErrorResponseDoc
// @Failure 404 {object} APIErrorResponseDoc
// @Router /api/history/{id} [get]
func (s *Site) handleAPIHistoryDetail(w http.ResponseWriter, r *http.Request) {
	id, ok := history.ParseID(r.PathValue("id"))
	if !ok {
		writeJSON(w, http.StatusBadRequest, apiErrorResponse{Error: apiErrorBody{Code: "bad_request", Message: "invalid history id"}})
		return
	}
	item, err := s.history.Get(r.Context(), id)
	if err != nil {
		writeAPIError(w, err)
		return
	}
	writeJSONWithRequest(w, r, http.StatusOK, resourceResponse[domain.HistoryEvent]{Data: item})
}

// handleAPIHistoryCreate godoc
// @Summary Create history event
// @Tags History
// @Accept json
// @Produce json
// @Param payload body CreateHistoryRequestDoc true "History payload"
// @Security SessionAuth
// @Success 201 {object} APIHistoryResponseDoc
// @Failure 400 {object} APIErrorResponseDoc
// @Failure 409 {object} APIErrorResponseDoc
// @Router /api/history [post]
func (s *Site) handleAPIHistoryCreate(w http.ResponseWriter, r *http.Request) {
	var body createHistoryRequest
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeJSON(w, http.StatusBadRequest, apiErrorResponse{Error: apiErrorBody{Code: "bad_request", Message: "invalid json body"}})
		return
	}

	item, err := s.history.Create(r.Context(), history.CreateInput(body))
	if err != nil {
		writeAPIError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, resourceResponse[domain.HistoryEvent]{Data: item})
}

// handleAPIHistoryUpdate godoc
// @Summary Update history event
// @Tags History
// @Accept json
// @Produce json
// @Param id path int true "History event ID"
// @Param payload body UpdateHistoryRequestDoc true "History payload"
// @Security SessionAuth
// @Success 200 {object} APIHistoryResponseDoc
// @Failure 400 {object} APIErrorResponseDoc
// @Failure 404 {object} APIErrorResponseDoc
// @Failure 409 {object} APIErrorResponseDoc
// @Router /api/history/{id} [patch]
func (s *Site) handleAPIHistoryUpdate(w http.ResponseWriter, r *http.Request) {
	id, ok := history.ParseID(r.PathValue("id"))
	if !ok {
		writeJSON(w, http.StatusBadRequest, apiErrorResponse{Error: apiErrorBody{Code: "bad_request", Message: "invalid history id"}})
		return
	}

	current, err := s.history.Get(r.Context(), id)
	if err != nil {
		writeAPIError(w, err)
		return
	}

	var body updateHistoryRequest
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeJSON(w, http.StatusBadRequest, apiErrorResponse{Error: apiErrorBody{Code: "bad_request", Message: "invalid json body"}})
		return
	}

	item, err := s.history.Update(r.Context(), id, history.UpdateInput{
		Title:       chooseString(body.Title, current.Title),
		Description: chooseString(body.Description, current.Event),
		EventYear:   chooseString(body.EventYear, current.Date),
	})
	if err != nil {
		writeAPIError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, resourceResponse[domain.HistoryEvent]{Data: item})
}

// handleAPIHistoryDelete godoc
// @Summary Delete history event
// @Tags History
// @Param id path int true "History event ID"
// @Security SessionAuth
// @Success 204
// @Failure 400 {object} APIErrorResponseDoc
// @Failure 404 {object} APIErrorResponseDoc
// @Failure 409 {object} APIErrorResponseDoc
// @Router /api/history/{id} [delete]
func (s *Site) handleAPIHistoryDelete(w http.ResponseWriter, r *http.Request) {
	id, ok := history.ParseID(r.PathValue("id"))
	if !ok {
		writeJSON(w, http.StatusBadRequest, apiErrorResponse{Error: apiErrorBody{Code: "bad_request", Message: "invalid history id"}})
		return
	}
	if err := s.history.Delete(r.Context(), id); err != nil {
		writeAPIError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
