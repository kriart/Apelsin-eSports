package web

import (
	"encoding/json"
	"net/http"

	"apelsin-esports/internal/domain"
	"apelsin-esports/internal/games"
	"apelsin-esports/internal/matches"
)

type createMatchRequest struct {
	TeamID   int    `json:"teamId"`
	Opponent string `json:"opponent"`
	Event    string `json:"event"`
	Date     string `json:"date"`
	Status   string `json:"status"`
	Score    string `json:"score"`
}

type updateMatchRequest struct {
	TeamID   *int    `json:"teamId"`
	Opponent *string `json:"opponent"`
	Event    *string `json:"event"`
	Date     *string `json:"date"`
	Status   *string `json:"status"`
	Score    *string `json:"score"`
}

// handleAPIMatchesList godoc
// @Summary List matches
// @Tags Matches
// @Produce json
// @Param game query string false "Game slug"
// @Param status query string false "Match status" Enums(upcoming,past)
// @Param page query int false "Page" default(1)
// @Param per_page query int false "Items per page" default(10)
// @Success 200 {object} APIPaginatedMatchResponseDoc
// @Failure 500 {object} APIErrorResponseDoc
// @Router /api/matches [get]
func (s *Site) handleAPIMatchesList(w http.ResponseWriter, r *http.Request) {
	page := parsePositiveInt(r.URL.Query().Get("page"), 1)
	perPage := clampPerPage(parsePositiveInt(r.URL.Query().Get("per_page"), 10))
	game := games.NormalizeSlug(r.URL.Query().Get("game"), true)
	status := r.URL.Query().Get("status")

	result, err := s.matches.ListPage(r.Context(), matches.ListOptions{Game: game, Status: status, Page: page, PerPage: perPage})
	if err != nil {
		writeAPIError(w, err)
		return
	}

	writePaginationLinks(w, r, result.Page, result.PerPage, result.TotalPages)
	writeJSONWithRequest(w, r, http.StatusOK, paginatedResponse[domain.Match]{
		Data: result.Items,
		Meta: paginationMeta{
			Page:       result.Page,
			PerPage:    result.PerPage,
			Total:      result.Total,
			TotalPages: result.TotalPages,
		},
	})
}

// handleAPIMatchDetail godoc
// @Summary Get match
// @Tags Matches
// @Produce json
// @Param id path int true "Match ID"
// @Success 200 {object} APIMatchResponseDoc
// @Failure 400 {object} APIErrorResponseDoc
// @Failure 404 {object} APIErrorResponseDoc
// @Router /api/matches/{id} [get]
func (s *Site) handleAPIMatchDetail(w http.ResponseWriter, r *http.Request) {
	id, ok := matches.ParseID(r.PathValue("id"))
	if !ok {
		writeJSON(w, http.StatusBadRequest, apiErrorResponse{Error: apiErrorBody{Code: "bad_request", Message: "invalid match id"}})
		return
	}
	item, err := s.matches.Get(r.Context(), id)
	if err != nil {
		writeAPIError(w, err)
		return
	}
	writeJSONWithRequest(w, r, http.StatusOK, resourceResponse[domain.Match]{Data: item})
}

// handleAPIMatchesCreate godoc
// @Summary Create match
// @Tags Matches
// @Accept json
// @Produce json
// @Param payload body CreateMatchRequestDoc true "Match payload"
// @Security SessionAuth
// @Success 201 {object} APIMatchResponseDoc
// @Failure 400 {object} APIErrorResponseDoc
// @Failure 409 {object} APIErrorResponseDoc
// @Router /api/matches [post]
func (s *Site) handleAPIMatchesCreate(w http.ResponseWriter, r *http.Request) {
	var body createMatchRequest
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeJSON(w, http.StatusBadRequest, apiErrorResponse{Error: apiErrorBody{Code: "bad_request", Message: "invalid json body"}})
		return
	}

	item, err := s.matches.Create(r.Context(), matches.CreateInput(body))
	if err != nil {
		writeAPIError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, resourceResponse[domain.Match]{Data: item})
}

// handleAPIMatchUpdate godoc
// @Summary Update match
// @Tags Matches
// @Accept json
// @Produce json
// @Param id path int true "Match ID"
// @Param payload body UpdateMatchRequestDoc true "Match payload"
// @Security SessionAuth
// @Success 200 {object} APIMatchResponseDoc
// @Failure 400 {object} APIErrorResponseDoc
// @Failure 404 {object} APIErrorResponseDoc
// @Failure 409 {object} APIErrorResponseDoc
// @Router /api/matches/{id} [patch]
func (s *Site) handleAPIMatchUpdate(w http.ResponseWriter, r *http.Request) {
	id, ok := matches.ParseID(r.PathValue("id"))
	if !ok {
		writeJSON(w, http.StatusBadRequest, apiErrorResponse{Error: apiErrorBody{Code: "bad_request", Message: "invalid match id"}})
		return
	}

	current, err := s.matches.Get(r.Context(), id)
	if err != nil {
		writeAPIError(w, err)
		return
	}

	var body updateMatchRequest
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeJSON(w, http.StatusBadRequest, apiErrorResponse{Error: apiErrorBody{Code: "bad_request", Message: "invalid json body"}})
		return
	}

	item, err := s.matches.Update(r.Context(), id, matches.UpdateInput{
		TeamID:   chooseInt(body.TeamID, current.TeamID),
		Opponent: chooseString(body.Opponent, current.Opponent),
		Event:    chooseString(body.Event, current.Event),
		Date:     chooseString(body.Date, current.Date),
		Status:   chooseString(body.Status, current.Status),
		Score:    chooseString(body.Score, current.Score),
	})
	if err != nil {
		writeAPIError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, resourceResponse[domain.Match]{Data: item})
}

// handleAPIMatchDelete godoc
// @Summary Delete match
// @Tags Matches
// @Param id path int true "Match ID"
// @Security SessionAuth
// @Success 204
// @Failure 400 {object} APIErrorResponseDoc
// @Failure 404 {object} APIErrorResponseDoc
// @Failure 409 {object} APIErrorResponseDoc
// @Router /api/matches/{id} [delete]
func (s *Site) handleAPIMatchDelete(w http.ResponseWriter, r *http.Request) {
	id, ok := matches.ParseID(r.PathValue("id"))
	if !ok {
		writeJSON(w, http.StatusBadRequest, apiErrorResponse{Error: apiErrorBody{Code: "bad_request", Message: "invalid match id"}})
		return
	}
	if err := s.matches.Delete(r.Context(), id); err != nil {
		writeAPIError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
