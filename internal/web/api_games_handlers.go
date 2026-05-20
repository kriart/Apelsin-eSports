package web

import (
	"encoding/json"
	"net/http"

	"apelsin-esports/internal/domain"
	"apelsin-esports/internal/games"
)

type createGameRequest struct {
	Name string `json:"name"`
	Slug string `json:"slug"`
}

type updateGameRequest struct {
	Name *string `json:"name"`
	Slug *string `json:"slug"`
}

// handleAPIGamesList godoc
// @Summary List games
// @Tags Games
// @Produce json
// @Param page query int false "Page" default(1)
// @Param per_page query int false "Items per page" default(10)
// @Success 200 {object} APIPaginatedGamesResponseDoc
// @Failure 500 {object} APIErrorResponseDoc
// @Router /api/games [get]
func (s *Site) handleAPIGamesList(w http.ResponseWriter, r *http.Request) {
	page := parsePositiveInt(r.URL.Query().Get("page"), 1)
	perPage := clampPerPage(parsePositiveInt(r.URL.Query().Get("per_page"), 10))

	result, err := s.games.ListPage(r.Context(), games.ListOptions{Page: page, PerPage: perPage})
	if err != nil {
		writeAPIError(w, err)
		return
	}

	writePaginationLinks(w, r, result.Page, result.PerPage, result.TotalPages)
	writeJSONWithRequest(w, r, http.StatusOK, paginatedResponse[domain.Game]{
		Data: result.Items,
		Meta: paginationMeta{
			Page:       result.Page,
			PerPage:    result.PerPage,
			Total:      result.Total,
			TotalPages: result.TotalPages,
		},
	})
}

// handleAPIGameDetail godoc
// @Summary Get game
// @Tags Games
// @Produce json
// @Param id path int true "Game ID"
// @Success 200 {object} APIGameResponseDoc
// @Failure 400 {object} APIErrorResponseDoc
// @Failure 404 {object} APIErrorResponseDoc
// @Router /api/games/{id} [get]
func (s *Site) handleAPIGameDetail(w http.ResponseWriter, r *http.Request) {
	id, ok := games.ParseID(r.PathValue("id"))
	if !ok {
		writeJSON(w, http.StatusBadRequest, apiErrorResponse{Error: apiErrorBody{Code: "bad_request", Message: "invalid game id"}})
		return
	}
	item, err := s.games.Get(r.Context(), id)
	if err != nil {
		writeAPIError(w, err)
		return
	}
	writeJSONWithRequest(w, r, http.StatusOK, resourceResponse[domain.Game]{Data: item})
}

// handleAPIGamesCreate godoc
// @Summary Create game
// @Tags Games
// @Accept json
// @Produce json
// @Param payload body CreateGameRequestDoc true "Game payload"
// @Security SessionAuth
// @Success 201 {object} APIGameResponseDoc
// @Failure 400 {object} APIErrorResponseDoc
// @Failure 409 {object} APIErrorResponseDoc
// @Router /api/games [post]
func (s *Site) handleAPIGamesCreate(w http.ResponseWriter, r *http.Request) {
	var body createGameRequest
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeJSON(w, http.StatusBadRequest, apiErrorResponse{Error: apiErrorBody{Code: "bad_request", Message: "invalid json body"}})
		return
	}

	item, err := s.games.Create(r.Context(), games.CreateInput(body))
	if err != nil {
		writeAPIError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, resourceResponse[domain.Game]{Data: item})
}

// handleAPIGameUpdate godoc
// @Summary Update game
// @Tags Games
// @Accept json
// @Produce json
// @Param id path int true "Game ID"
// @Param payload body UpdateGameRequestDoc true "Game payload"
// @Security SessionAuth
// @Success 200 {object} APIGameResponseDoc
// @Failure 400 {object} APIErrorResponseDoc
// @Failure 404 {object} APIErrorResponseDoc
// @Failure 409 {object} APIErrorResponseDoc
// @Router /api/games/{id} [patch]
func (s *Site) handleAPIGameUpdate(w http.ResponseWriter, r *http.Request) {
	id, ok := games.ParseID(r.PathValue("id"))
	if !ok {
		writeJSON(w, http.StatusBadRequest, apiErrorResponse{Error: apiErrorBody{Code: "bad_request", Message: "invalid game id"}})
		return
	}

	current, err := s.games.Get(r.Context(), id)
	if err != nil {
		writeAPIError(w, err)
		return
	}

	var body updateGameRequest
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeJSON(w, http.StatusBadRequest, apiErrorResponse{Error: apiErrorBody{Code: "bad_request", Message: "invalid json body"}})
		return
	}

	item, err := s.games.Update(r.Context(), id, games.UpdateInput{
		Name: chooseString(body.Name, current.Name),
		Slug: chooseString(body.Slug, current.Slug),
	})
	if err != nil {
		writeAPIError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, resourceResponse[domain.Game]{Data: item})
}

// handleAPIGameDelete godoc
// @Summary Delete game
// @Tags Games
// @Param id path int true "Game ID"
// @Security SessionAuth
// @Success 204
// @Failure 400 {object} APIErrorResponseDoc
// @Failure 404 {object} APIErrorResponseDoc
// @Failure 409 {object} APIErrorResponseDoc
// @Router /api/games/{id} [delete]
func (s *Site) handleAPIGameDelete(w http.ResponseWriter, r *http.Request) {
	id, ok := games.ParseID(r.PathValue("id"))
	if !ok {
		writeJSON(w, http.StatusBadRequest, apiErrorResponse{Error: apiErrorBody{Code: "bad_request", Message: "invalid game id"}})
		return
	}
	if err := s.games.Delete(r.Context(), id); err != nil {
		writeAPIError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
