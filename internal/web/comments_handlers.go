package web

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"

	"apelsin-esports/internal/apperrors"
	"apelsin-esports/internal/comments"
	"apelsin-esports/internal/news"
)

func (s *Site) handleCommentCreateForm(w http.ResponseWriter, r *http.Request) {
	session := sessionFromRequest(r)
	id, ok := news.ParseID(r.PathValue("id"))
	if !ok {
		s.renderErrorPage(w, r, http.StatusNotFound, "Новость не найдена", "Некорректный идентификатор новости.")
		return
	}
	article, err := s.news.Get(r.Context(), id)
	if err != nil {
		s.renderDomainError(w, r, err, "Новость не найдена")
		return
	}

	s.renderPage(w, "comment_form", CommentFormPageData{
		BasePageData: s.basePageData(r, session, "Новый комментарий", "news"),
		FormTitle:    "Новый комментарий",
		SubmitLabel:  "Сохранить",
		Action:       withAuth(fmt.Sprintf("/news/%d/comments", article.ID), session.Authenticated),
		CancelURL:    withAuth(fmt.Sprintf("/news/%d", article.ID), session.Authenticated),
		Article:      article,
		Errors:       map[string]string{},
	})
}

func (s *Site) handleCommentCreate(w http.ResponseWriter, r *http.Request) {
	session := sessionFromRequest(r)
	articleID, ok := news.ParseID(r.PathValue("id"))
	if !ok {
		s.renderErrorPage(w, r, http.StatusNotFound, "Новость не найдена", "Некорректный идентификатор новости.")
		return
	}
	if err := r.ParseForm(); err != nil {
		s.renderErrorPage(w, r, http.StatusBadRequest, "Некорректные данные", "Не удалось разобрать форму комментария.")
		return
	}

	input := comments.CreateInput{
		AuthorName: r.FormValue("authorName"),
		Body:       r.FormValue("body"),
	}

	_, article, err := s.comments.Create(r.Context(), articleID, input)
	if err != nil {
		if validation, ok := err.(*apperrors.ValidationError); ok {
			articleForForm, articleErr := s.news.Get(r.Context(), articleID)
			if articleErr != nil {
				s.renderDomainError(w, r, articleErr, "Новость не найдена")
				return
			}
			s.renderPage(w, "comment_form", CommentFormPageData{
				BasePageData: s.basePageData(r, session, "Новый комментарий", "news"),
				FormTitle:    "Новый комментарий",
				SubmitLabel:  "Сохранить",
				Action:       withAuth(fmt.Sprintf("/news/%d/comments", articleForForm.ID), session.Authenticated),
				CancelURL:    withAuth(fmt.Sprintf("/news/%d", articleForForm.ID), session.Authenticated),
				Article:      articleForForm,
				Values:       commentFormValues(input),
				Errors:       validation.Fields,
			})
			return
		}
		s.renderDomainError(w, r, err, "Не удалось создать комментарий")
		return
	}

	http.Redirect(w, r, buildCurrentURL(fmt.Sprintf("/news/%d", article.ID), url.Values{
		"auth":    optionalAuthValue(session),
		"success": {"comment-created"},
	}), http.StatusSeeOther)
}

func (s *Site) handleCommentEditForm(w http.ResponseWriter, r *http.Request) {
	session := sessionFromRequest(r)
	articleID, articleOK := news.ParseID(r.PathValue("id"))
	commentID, commentOK := comments.ParseID(r.PathValue("commentID"))
	if !articleOK || !commentOK {
		s.renderErrorPage(w, r, http.StatusNotFound, "Комментарий не найден", "Некорректные идентификаторы.")
		return
	}

	comment, article, err := s.comments.Get(r.Context(), articleID, commentID)
	if err != nil {
		s.renderDomainError(w, r, err, "Комментарий не найден")
		return
	}

	s.renderPage(w, "comment_form", CommentFormPageData{
		BasePageData: s.basePageData(r, session, "Редактирование комментария", "news"),
		FormTitle:    "Редактирование комментария",
		SubmitLabel:  "Сохранить",
		Action:       withAuth(fmt.Sprintf("/news/%d/comments/%d/edit", article.ID, comment.ID), session.Authenticated),
		CancelURL:    withAuth(fmt.Sprintf("/news/%d#comment-%d", article.ID, comment.ID), session.Authenticated),
		Article:      article,
		Values: CommentFormValues{
			AuthorName: comment.AuthorName,
			Body:       comment.Body,
		},
		Errors: map[string]string{},
	})
}

func (s *Site) handleCommentUpdate(w http.ResponseWriter, r *http.Request) {
	session := sessionFromRequest(r)
	articleID, articleOK := news.ParseID(r.PathValue("id"))
	commentID, commentOK := comments.ParseID(r.PathValue("commentID"))
	if !articleOK || !commentOK {
		s.renderErrorPage(w, r, http.StatusNotFound, "Комментарий не найден", "Некорректные идентификаторы.")
		return
	}
	if err := r.ParseForm(); err != nil {
		s.renderErrorPage(w, r, http.StatusBadRequest, "Некорректные данные", "Не удалось разобрать форму комментария.")
		return
	}

	input := comments.UpdateInput{
		AuthorName: r.FormValue("authorName"),
		Body:       r.FormValue("body"),
	}

	_, article, err := s.comments.Update(r.Context(), articleID, commentID, input)
	if err != nil {
		if validation, ok := err.(*apperrors.ValidationError); ok {
			articleForForm, articleErr := s.news.Get(r.Context(), articleID)
			if articleErr != nil {
				s.renderDomainError(w, r, articleErr, "Новость не найдена")
				return
			}
			s.renderPage(w, "comment_form", CommentFormPageData{
				BasePageData: s.basePageData(r, session, "Редактирование комментария", "news"),
				FormTitle:    "Редактирование комментария",
				SubmitLabel:  "Сохранить",
				Action:       withAuth(fmt.Sprintf("/news/%d/comments/%d/edit", articleForForm.ID, commentID), session.Authenticated),
				CancelURL:    withAuth(fmt.Sprintf("/news/%d#comment-%d", articleForForm.ID, commentID), session.Authenticated),
				Article:      articleForForm,
				Values:       commentFormValues(comments.CreateInput(input)),
				Errors:       validation.Fields,
			})
			return
		}
		s.renderDomainError(w, r, err, "Не удалось обновить комментарий")
		return
	}

	http.Redirect(w, r, buildCurrentURL(fmt.Sprintf("/news/%d", article.ID), url.Values{
		"auth":    optionalAuthValue(session),
		"success": {"comment-updated"},
	}), http.StatusSeeOther)
}

func (s *Site) handleCommentDelete(w http.ResponseWriter, r *http.Request) {
	session := sessionFromRequest(r)
	articleID, articleOK := news.ParseID(r.PathValue("id"))
	commentID, commentOK := comments.ParseID(r.PathValue("commentID"))
	if !articleOK || !commentOK {
		s.renderErrorPage(w, r, http.StatusNotFound, "Комментарий не найден", "Некорректные идентификаторы.")
		return
	}

	article, err := s.comments.Delete(r.Context(), articleID, commentID)
	if err != nil {
		s.renderDomainError(w, r, err, "Не удалось удалить комментарий")
		return
	}

	http.Redirect(w, r, buildCurrentURL(fmt.Sprintf("/news/%d", article.ID), url.Values{
		"auth":    optionalAuthValue(session),
		"success": {"comment-deleted"},
	}), http.StatusSeeOther)
}

func (s *Site) handleCommentEvents(w http.ResponseWriter, r *http.Request) {
	id, ok := news.ParseID(r.PathValue("id"))
	if !ok {
		http.Error(w, "invalid article id", http.StatusBadRequest)
		return
	}

	events, unsubscribe, err := s.comments.Subscribe(r.Context(), id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	defer unsubscribe()

	controller := http.NewResponseController(w)

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no")
	if _, err := fmt.Fprint(w, ": connected\n\n"); err != nil {
		return
	}
	if err := controller.Flush(); err != nil {
		http.Error(w, "streaming unsupported", http.StatusInternalServerError)
		return
	}

	for {
		select {
		case <-r.Context().Done():
			return
		case event := <-events:
			payload, _ := json.Marshal(event)
			_, _ = fmt.Fprintf(w, "event: comment\ndata: %s\n\n", payload)
			if err := controller.Flush(); err != nil {
				return
			}
		}
	}
}

func commentFormValues(input comments.CreateInput) CommentFormValues {
	return CommentFormValues{
		AuthorName: input.AuthorName,
		Body:       input.Body,
	}
}
