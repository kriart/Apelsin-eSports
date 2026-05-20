package web

import (
	"encoding/json"
	"net/http"

	"apelsin-esports/internal/domain"
	"apelsin-esports/internal/games"
	"apelsin-esports/internal/news"
)

type createNewsRequest struct {
	Title       string `json:"title"`
	Game        string `json:"game"`
	Summary     string `json:"summary"`
	Body        string `json:"body"`
	Image       string `json:"image"`
	Featured    bool   `json:"featured"`
	PublishedAt string `json:"publishedAt"`
}

type updateNewsRequest struct {
	Title       *string `json:"title"`
	Game        *string `json:"game"`
	Summary     *string `json:"summary"`
	Body        *string `json:"body"`
	Image       *string `json:"image"`
	Featured    *bool   `json:"featured"`
	PublishedAt *string `json:"publishedAt"`
}

// handleAPINewsList godoc
// @Summary List news
// @Tags News
// @Produce json
// @Param game query string false "Game slug"
// @Param page query int false "Page" default(1)
// @Param per_page query int false "Items per page" default(10)
// @Success 200 {object} APIPaginatedNewsResponseDoc
// @Failure 500 {object} APIErrorResponseDoc
// @Router /api/news [get]
func (s *Site) handleAPINewsList(w http.ResponseWriter, r *http.Request) {
	page := parsePositiveInt(r.URL.Query().Get("page"), 1)
	perPage := clampPerPage(parsePositiveInt(r.URL.Query().Get("per_page"), 10))
	game := games.NormalizeSlug(r.URL.Query().Get("game"), true)

	result, err := s.news.ListPage(r.Context(), news.ListOptions{Game: game, Page: page, PerPage: perPage})
	if err != nil {
		writeAPIError(w, err)
		return
	}

	writePaginationLinks(w, r, result.Page, result.PerPage, result.TotalPages)
	writeJSONWithRequest(w, r, http.StatusOK, paginatedResponse[domain.NewsArticle]{
		Data: result.Items,
		Meta: paginationMeta{
			Page:       result.Page,
			PerPage:    result.PerPage,
			Total:      result.Total,
			TotalPages: result.TotalPages,
		},
	})
}

// handleAPINewsDetail godoc
// @Summary Get news article
// @Tags News
// @Produce json
// @Param id path int true "News ID"
// @Success 200 {object} APINewsResponseDoc
// @Failure 400 {object} APIErrorResponseDoc
// @Failure 404 {object} APIErrorResponseDoc
// @Router /api/news/{id} [get]
func (s *Site) handleAPINewsDetail(w http.ResponseWriter, r *http.Request) {
	id, ok := news.ParseID(r.PathValue("id"))
	if !ok {
		writeJSON(w, http.StatusBadRequest, apiErrorResponse{Error: apiErrorBody{Code: "bad_request", Message: "invalid news id"}})
		return
	}
	item, err := s.news.Get(r.Context(), id)
	if err != nil {
		writeAPIError(w, err)
		return
	}
	writeJSONWithRequest(w, r, http.StatusOK, resourceResponse[domain.NewsArticle]{Data: item})
}

// handleAPINewsCreate godoc
// @Summary Create news article
// @Tags News
// @Accept json
// @Produce json
// @Param payload body CreateNewsRequestDoc true "News payload"
// @Security SessionAuth
// @Success 201 {object} APINewsResponseDoc
// @Failure 400 {object} APIErrorResponseDoc
// @Failure 409 {object} APIErrorResponseDoc
// @Router /api/news [post]
func (s *Site) handleAPINewsCreate(w http.ResponseWriter, r *http.Request) {
	var body createNewsRequest
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeJSON(w, http.StatusBadRequest, apiErrorResponse{Error: apiErrorBody{Code: "bad_request", Message: "invalid json body"}})
		return
	}

	item, err := s.news.Create(r.Context(), news.CreateInput(body))
	if err != nil {
		writeAPIError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, resourceResponse[domain.NewsArticle]{Data: item})
}

// handleAPINewsUpdate godoc
// @Summary Update news article
// @Tags News
// @Accept json
// @Produce json
// @Param id path int true "News ID"
// @Param payload body UpdateNewsRequestDoc true "News payload"
// @Security SessionAuth
// @Success 200 {object} APINewsResponseDoc
// @Failure 400 {object} APIErrorResponseDoc
// @Failure 404 {object} APIErrorResponseDoc
// @Failure 409 {object} APIErrorResponseDoc
// @Router /api/news/{id} [patch]
func (s *Site) handleAPINewsUpdate(w http.ResponseWriter, r *http.Request) {
	id, ok := news.ParseID(r.PathValue("id"))
	if !ok {
		writeJSON(w, http.StatusBadRequest, apiErrorResponse{Error: apiErrorBody{Code: "bad_request", Message: "invalid news id"}})
		return
	}

	current, err := s.news.Get(r.Context(), id)
	if err != nil {
		writeAPIError(w, err)
		return
	}

	var body updateNewsRequest
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeJSON(w, http.StatusBadRequest, apiErrorResponse{Error: apiErrorBody{Code: "bad_request", Message: "invalid json body"}})
		return
	}

	input := news.UpdateInput{
		Title:       chooseString(body.Title, current.Title),
		Game:        chooseString(body.Game, current.Game),
		Summary:     chooseString(body.Summary, current.Content),
		Body:        chooseString(body.Body, current.Body),
		Image:       chooseString(body.Image, current.Image),
		Featured:    chooseBool(body.Featured, current.Featured),
		PublishedAt: chooseString(body.PublishedAt, current.Date),
	}

	item, err := s.news.Update(r.Context(), id, input)
	if err != nil {
		writeAPIError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, resourceResponse[domain.NewsArticle]{Data: item})
}

// handleAPINewsDelete godoc
// @Summary Delete news article
// @Tags News
// @Param id path int true "News ID"
// @Security SessionAuth
// @Success 204
// @Failure 400 {object} APIErrorResponseDoc
// @Failure 404 {object} APIErrorResponseDoc
// @Router /api/news/{id} [delete]
func (s *Site) handleAPINewsDelete(w http.ResponseWriter, r *http.Request) {
	id, ok := news.ParseID(r.PathValue("id"))
	if !ok {
		writeJSON(w, http.StatusBadRequest, apiErrorResponse{Error: apiErrorBody{Code: "bad_request", Message: "invalid news id"}})
		return
	}

	if err := s.news.Delete(r.Context(), id); err != nil {
		writeAPIError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
