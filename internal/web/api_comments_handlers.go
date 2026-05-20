package web

import (
	"encoding/json"
	"net/http"

	"apelsin-esports/internal/comments"
	"apelsin-esports/internal/domain"
	"apelsin-esports/internal/news"
)

type createCommentRequest struct {
	AuthorName string `json:"authorName"`
	Body       string `json:"body"`
}

type updateCommentRequest struct {
	AuthorName *string `json:"authorName"`
	Body       *string `json:"body"`
}

// handleAPICommentsList godoc
// @Summary List comments for article
// @Tags Comments
// @Produce json
// @Param id path int true "News ID"
// @Param page query int false "Page" default(1)
// @Param per_page query int false "Items per page" default(10)
// @Success 200 {object} APIPaginatedCommentResponseDoc
// @Failure 400 {object} APIErrorResponseDoc
// @Failure 404 {object} APIErrorResponseDoc
// @Router /api/news/{id}/comments [get]
func (s *Site) handleAPICommentsList(w http.ResponseWriter, r *http.Request) {
	articleID, ok := news.ParseID(r.PathValue("id"))
	if !ok {
		writeJSON(w, http.StatusBadRequest, apiErrorResponse{Error: apiErrorBody{Code: "bad_request", Message: "invalid news id"}})
		return
	}

	page := parsePositiveInt(r.URL.Query().Get("page"), 1)
	perPage := clampPerPage(parsePositiveInt(r.URL.Query().Get("per_page"), 10))
	result, _, err := s.comments.ListPageByArticle(r.Context(), articleID, comments.ListOptions{Page: page, PerPage: perPage})
	if err != nil {
		writeAPIError(w, err)
		return
	}

	writePaginationLinks(w, r, result.Page, result.PerPage, result.TotalPages)
	writeJSONWithRequest(w, r, http.StatusOK, paginatedResponse[domain.Comment]{
		Data: result.Items,
		Meta: paginationMeta{
			Page:       result.Page,
			PerPage:    result.PerPage,
			Total:      result.Total,
			TotalPages: result.TotalPages,
		},
	})
}

// handleAPICommentDetail godoc
// @Summary Get comment
// @Tags Comments
// @Produce json
// @Param id path int true "News ID"
// @Param commentID path int true "Comment ID"
// @Success 200 {object} APICommentResponseDoc
// @Failure 400 {object} APIErrorResponseDoc
// @Failure 404 {object} APIErrorResponseDoc
// @Router /api/news/{id}/comments/{commentID} [get]
func (s *Site) handleAPICommentDetail(w http.ResponseWriter, r *http.Request) {
	articleID, articleOK := news.ParseID(r.PathValue("id"))
	commentID, commentOK := comments.ParseID(r.PathValue("commentID"))
	if !articleOK || !commentOK {
		writeJSON(w, http.StatusBadRequest, apiErrorResponse{Error: apiErrorBody{Code: "bad_request", Message: "invalid identifiers"}})
		return
	}

	item, _, err := s.comments.Get(r.Context(), articleID, commentID)
	if err != nil {
		writeAPIError(w, err)
		return
	}
	writeJSONWithRequest(w, r, http.StatusOK, resourceResponse[domain.Comment]{Data: item})
}

// handleAPICommentsCreate godoc
// @Summary Create comment for article
// @Tags Comments
// @Accept json
// @Produce json
// @Param id path int true "News ID"
// @Param payload body CreateCommentRequestDoc true "Comment payload"
// @Security SessionAuth
// @Success 201 {object} APICommentResponseDoc
// @Failure 400 {object} APIErrorResponseDoc
// @Failure 404 {object} APIErrorResponseDoc
// @Router /api/news/{id}/comments [post]
func (s *Site) handleAPICommentsCreate(w http.ResponseWriter, r *http.Request) {
	articleID, ok := news.ParseID(r.PathValue("id"))
	if !ok {
		writeJSON(w, http.StatusBadRequest, apiErrorResponse{Error: apiErrorBody{Code: "bad_request", Message: "invalid news id"}})
		return
	}

	var body createCommentRequest
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeJSON(w, http.StatusBadRequest, apiErrorResponse{Error: apiErrorBody{Code: "bad_request", Message: "invalid json body"}})
		return
	}

	item, _, err := s.comments.Create(r.Context(), articleID, comments.CreateInput(body))
	if err != nil {
		writeAPIError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, resourceResponse[domain.Comment]{Data: item})
}

// handleAPICommentUpdate godoc
// @Summary Update comment
// @Tags Comments
// @Accept json
// @Produce json
// @Param id path int true "News ID"
// @Param commentID path int true "Comment ID"
// @Param payload body UpdateCommentRequestDoc true "Comment payload"
// @Security SessionAuth
// @Success 200 {object} APICommentResponseDoc
// @Failure 400 {object} APIErrorResponseDoc
// @Failure 404 {object} APIErrorResponseDoc
// @Router /api/news/{id}/comments/{commentID} [patch]
func (s *Site) handleAPICommentUpdate(w http.ResponseWriter, r *http.Request) {
	articleID, articleOK := news.ParseID(r.PathValue("id"))
	commentID, commentOK := comments.ParseID(r.PathValue("commentID"))
	if !articleOK || !commentOK {
		writeJSON(w, http.StatusBadRequest, apiErrorResponse{Error: apiErrorBody{Code: "bad_request", Message: "invalid identifiers"}})
		return
	}

	current, _, err := s.comments.Get(r.Context(), articleID, commentID)
	if err != nil {
		writeAPIError(w, err)
		return
	}

	var body updateCommentRequest
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeJSON(w, http.StatusBadRequest, apiErrorResponse{Error: apiErrorBody{Code: "bad_request", Message: "invalid json body"}})
		return
	}

	item, _, err := s.comments.Update(r.Context(), articleID, commentID, comments.UpdateInput{
		AuthorName: chooseString(body.AuthorName, current.AuthorName),
		Body:       chooseString(body.Body, current.Body),
	})
	if err != nil {
		writeAPIError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, resourceResponse[domain.Comment]{Data: item})
}

// handleAPICommentDelete godoc
// @Summary Delete comment
// @Tags Comments
// @Param id path int true "News ID"
// @Param commentID path int true "Comment ID"
// @Security SessionAuth
// @Success 204
// @Failure 400 {object} APIErrorResponseDoc
// @Failure 404 {object} APIErrorResponseDoc
// @Router /api/news/{id}/comments/{commentID} [delete]
func (s *Site) handleAPICommentDelete(w http.ResponseWriter, r *http.Request) {
	articleID, articleOK := news.ParseID(r.PathValue("id"))
	commentID, commentOK := comments.ParseID(r.PathValue("commentID"))
	if !articleOK || !commentOK {
		writeJSON(w, http.StatusBadRequest, apiErrorResponse{Error: apiErrorBody{Code: "bad_request", Message: "invalid identifiers"}})
		return
	}

	if _, err := s.comments.Delete(r.Context(), articleID, commentID); err != nil {
		writeAPIError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
