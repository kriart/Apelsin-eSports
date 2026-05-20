package web

import (
	"encoding/json"
	"net/http"

	"apelsin-esports/internal/domain"
	"apelsin-esports/internal/games"
	"apelsin-esports/internal/players"
)

type createPlayerRequest struct {
	TeamID   int    `json:"teamId"`
	Name     string `json:"name"`
	Nickname string `json:"nickname"`
	Rating   string `json:"rating"`
	Photo    string `json:"photo"`
}

type updatePlayerRequest struct {
	TeamID   *int    `json:"teamId"`
	Name     *string `json:"name"`
	Nickname *string `json:"nickname"`
	Rating   *string `json:"rating"`
	Photo    *string `json:"photo"`
}

// handleAPIPlayersList godoc
// @Summary List players
// @Tags Players
// @Produce json
// @Param game query string false "Game slug"
// @Param team_id query int false "Team ID"
// @Param page query int false "Page" default(1)
// @Param per_page query int false "Items per page" default(10)
// @Success 200 {object} APIPaginatedPlayerResponseDoc
// @Failure 500 {object} APIErrorResponseDoc
// @Router /api/players [get]
func (s *Site) handleAPIPlayersList(w http.ResponseWriter, r *http.Request) {
	page := parsePositiveInt(r.URL.Query().Get("page"), 1)
	perPage := clampPerPage(parsePositiveInt(r.URL.Query().Get("per_page"), 10))
	game := games.NormalizeSlug(r.URL.Query().Get("game"), true)
	teamID := parsePositiveInt(r.URL.Query().Get("team_id"), 0)

	result, err := s.players.ListPage(r.Context(), players.ListOptions{Game: game, TeamID: teamID, Page: page, PerPage: perPage})
	if err != nil {
		writeAPIError(w, err)
		return
	}

	writePaginationLinks(w, r, result.Page, result.PerPage, result.TotalPages)
	writeJSONWithRequest(w, r, http.StatusOK, paginatedResponse[domain.Player]{
		Data: result.Items,
		Meta: paginationMeta{
			Page:       result.Page,
			PerPage:    result.PerPage,
			Total:      result.Total,
			TotalPages: result.TotalPages,
		},
	})
}

// handleAPIPlayerDetail godoc
// @Summary Get player
// @Tags Players
// @Produce json
// @Param id path int true "Player ID"
// @Success 200 {object} APIPlayerResponseDoc
// @Failure 400 {object} APIErrorResponseDoc
// @Failure 404 {object} APIErrorResponseDoc
// @Router /api/players/{id} [get]
func (s *Site) handleAPIPlayerDetail(w http.ResponseWriter, r *http.Request) {
	id, ok := players.ParseID(r.PathValue("id"))
	if !ok {
		writeJSON(w, http.StatusBadRequest, apiErrorResponse{Error: apiErrorBody{Code: "bad_request", Message: "invalid player id"}})
		return
	}
	item, err := s.players.Get(r.Context(), id)
	if err != nil {
		writeAPIError(w, err)
		return
	}
	writeJSONWithRequest(w, r, http.StatusOK, resourceResponse[domain.Player]{Data: item})
}

// handleAPIPlayersCreate godoc
// @Summary Create player
// @Tags Players
// @Accept json
// @Produce json
// @Param payload body CreatePlayerRequestDoc true "Player payload"
// @Security SessionAuth
// @Success 201 {object} APIPlayerResponseDoc
// @Failure 400 {object} APIErrorResponseDoc
// @Failure 409 {object} APIErrorResponseDoc
// @Router /api/players [post]
func (s *Site) handleAPIPlayersCreate(w http.ResponseWriter, r *http.Request) {
	var body createPlayerRequest
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeJSON(w, http.StatusBadRequest, apiErrorResponse{Error: apiErrorBody{Code: "bad_request", Message: "invalid json body"}})
		return
	}

	item, err := s.players.Create(r.Context(), players.CreateInput(body))
	if err != nil {
		writeAPIError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, resourceResponse[domain.Player]{Data: item})
}

// handleAPIPlayerUpdate godoc
// @Summary Update player
// @Tags Players
// @Accept json
// @Produce json
// @Param id path int true "Player ID"
// @Param payload body UpdatePlayerRequestDoc true "Player payload"
// @Security SessionAuth
// @Success 200 {object} APIPlayerResponseDoc
// @Failure 400 {object} APIErrorResponseDoc
// @Failure 404 {object} APIErrorResponseDoc
// @Failure 409 {object} APIErrorResponseDoc
// @Router /api/players/{id} [patch]
func (s *Site) handleAPIPlayerUpdate(w http.ResponseWriter, r *http.Request) {
	id, ok := players.ParseID(r.PathValue("id"))
	if !ok {
		writeJSON(w, http.StatusBadRequest, apiErrorResponse{Error: apiErrorBody{Code: "bad_request", Message: "invalid player id"}})
		return
	}

	current, err := s.players.Get(r.Context(), id)
	if err != nil {
		writeAPIError(w, err)
		return
	}

	var body updatePlayerRequest
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeJSON(w, http.StatusBadRequest, apiErrorResponse{Error: apiErrorBody{Code: "bad_request", Message: "invalid json body"}})
		return
	}

	item, err := s.players.Update(r.Context(), id, players.UpdateInput{
		TeamID:   chooseInt(body.TeamID, current.TeamID),
		Name:     chooseString(body.Name, current.Name),
		Nickname: chooseString(body.Nickname, current.Nickname),
		Rating:   chooseString(body.Rating, anyToString(current.Rating)),
		Photo:    chooseString(body.Photo, current.Photo),
	})
	if err != nil {
		writeAPIError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, resourceResponse[domain.Player]{Data: item})
}

// handleAPIPlayerDelete godoc
// @Summary Delete player
// @Tags Players
// @Param id path int true "Player ID"
// @Security SessionAuth
// @Success 204
// @Failure 400 {object} APIErrorResponseDoc
// @Failure 404 {object} APIErrorResponseDoc
// @Failure 409 {object} APIErrorResponseDoc
// @Router /api/players/{id} [delete]
func (s *Site) handleAPIPlayerDelete(w http.ResponseWriter, r *http.Request) {
	id, ok := players.ParseID(r.PathValue("id"))
	if !ok {
		writeJSON(w, http.StatusBadRequest, apiErrorResponse{Error: apiErrorBody{Code: "bad_request", Message: "invalid player id"}})
		return
	}
	if err := s.players.Delete(r.Context(), id); err != nil {
		writeAPIError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
