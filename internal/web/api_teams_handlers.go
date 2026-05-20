package web

import (
	"encoding/json"
	"net/http"

	"apelsin-esports/internal/domain"
	"apelsin-esports/internal/games"
	"apelsin-esports/internal/teams"
)

type createTeamRequest struct {
	Game        string `json:"game"`
	Name        string `json:"name"`
	Description string `json:"description"`
}

type updateTeamRequest struct {
	Game        *string `json:"game"`
	Name        *string `json:"name"`
	Description *string `json:"description"`
}

// handleAPITeamsList godoc
// @Summary List teams
// @Tags Teams
// @Produce json
// @Param game query string false "Game slug"
// @Param page query int false "Page" default(1)
// @Param per_page query int false "Items per page" default(10)
// @Success 200 {object} APIPaginatedTeamResponseDoc
// @Failure 500 {object} APIErrorResponseDoc
// @Router /api/teams [get]
func (s *Site) handleAPITeamsList(w http.ResponseWriter, r *http.Request) {
	page := parsePositiveInt(r.URL.Query().Get("page"), 1)
	perPage := clampPerPage(parsePositiveInt(r.URL.Query().Get("per_page"), 10))
	game := games.NormalizeSlug(r.URL.Query().Get("game"), true)

	result, err := s.teams.ListPage(r.Context(), teams.ListOptions{Game: game, Page: page, PerPage: perPage})
	if err != nil {
		writeAPIError(w, err)
		return
	}

	writePaginationLinks(w, r, result.Page, result.PerPage, result.TotalPages)
	writeJSONWithRequest(w, r, http.StatusOK, paginatedResponse[domain.Team]{
		Data: result.Items,
		Meta: paginationMeta{
			Page:       result.Page,
			PerPage:    result.PerPage,
			Total:      result.Total,
			TotalPages: result.TotalPages,
		},
	})
}

// handleAPITeamDetail godoc
// @Summary Get team
// @Tags Teams
// @Produce json
// @Param id path int true "Team ID"
// @Success 200 {object} APITeamResponseDoc
// @Failure 400 {object} APIErrorResponseDoc
// @Failure 404 {object} APIErrorResponseDoc
// @Router /api/teams/{id} [get]
func (s *Site) handleAPITeamDetail(w http.ResponseWriter, r *http.Request) {
	id, ok := teams.ParseID(r.PathValue("id"))
	if !ok {
		writeJSON(w, http.StatusBadRequest, apiErrorResponse{Error: apiErrorBody{Code: "bad_request", Message: "invalid team id"}})
		return
	}
	item, err := s.teams.Get(r.Context(), id)
	if err != nil {
		writeAPIError(w, err)
		return
	}
	writeJSONWithRequest(w, r, http.StatusOK, resourceResponse[domain.Team]{Data: item})
}

// handleAPITeamsCreate godoc
// @Summary Create team
// @Tags Teams
// @Accept json
// @Produce json
// @Param payload body CreateTeamRequestDoc true "Team payload"
// @Security SessionAuth
// @Success 201 {object} APITeamResponseDoc
// @Failure 400 {object} APIErrorResponseDoc
// @Failure 409 {object} APIErrorResponseDoc
// @Router /api/teams [post]
func (s *Site) handleAPITeamsCreate(w http.ResponseWriter, r *http.Request) {
	var body createTeamRequest
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeJSON(w, http.StatusBadRequest, apiErrorResponse{Error: apiErrorBody{Code: "bad_request", Message: "invalid json body"}})
		return
	}

	item, err := s.teams.Create(r.Context(), teams.CreateInput(body))
	if err != nil {
		writeAPIError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, resourceResponse[domain.Team]{Data: item})
}

// handleAPITeamUpdate godoc
// @Summary Update team
// @Tags Teams
// @Accept json
// @Produce json
// @Param id path int true "Team ID"
// @Param payload body UpdateTeamRequestDoc true "Team payload"
// @Security SessionAuth
// @Success 200 {object} APITeamResponseDoc
// @Failure 400 {object} APIErrorResponseDoc
// @Failure 404 {object} APIErrorResponseDoc
// @Failure 409 {object} APIErrorResponseDoc
// @Router /api/teams/{id} [patch]
func (s *Site) handleAPITeamUpdate(w http.ResponseWriter, r *http.Request) {
	id, ok := teams.ParseID(r.PathValue("id"))
	if !ok {
		writeJSON(w, http.StatusBadRequest, apiErrorResponse{Error: apiErrorBody{Code: "bad_request", Message: "invalid team id"}})
		return
	}

	current, err := s.teams.Get(r.Context(), id)
	if err != nil {
		writeAPIError(w, err)
		return
	}

	var body updateTeamRequest
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeJSON(w, http.StatusBadRequest, apiErrorResponse{Error: apiErrorBody{Code: "bad_request", Message: "invalid json body"}})
		return
	}

	item, err := s.teams.Update(r.Context(), id, teams.UpdateInput{
		Game:        chooseString(body.Game, current.Game),
		Name:        chooseString(body.Name, current.Name),
		Description: chooseString(body.Description, current.Description),
	})
	if err != nil {
		writeAPIError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, resourceResponse[domain.Team]{Data: item})
}

// handleAPITeamDelete godoc
// @Summary Delete team
// @Tags Teams
// @Param id path int true "Team ID"
// @Security SessionAuth
// @Success 204
// @Failure 400 {object} APIErrorResponseDoc
// @Failure 404 {object} APIErrorResponseDoc
// @Failure 409 {object} APIErrorResponseDoc
// @Router /api/teams/{id} [delete]
func (s *Site) handleAPITeamDelete(w http.ResponseWriter, r *http.Request) {
	id, ok := teams.ParseID(r.PathValue("id"))
	if !ok {
		writeJSON(w, http.StatusBadRequest, apiErrorResponse{Error: apiErrorBody{Code: "bad_request", Message: "invalid team id"}})
		return
	}
	if err := s.teams.Delete(r.Context(), id); err != nil {
		writeAPIError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
