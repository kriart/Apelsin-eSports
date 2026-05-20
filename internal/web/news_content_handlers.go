package web

import (
	"fmt"
	"net/http"
	"net/url"
	"time"

	"apelsin-esports/internal/apperrors"
	"apelsin-esports/internal/news"
)

func (s *Site) handleNewsCreateForm(w http.ResponseWriter, r *http.Request) {
	session := sessionFromRequest(r)
	gameItems, err := s.loadGames(r.Context())
	if err != nil {
		s.renderErrorPage(w, r, http.StatusInternalServerError, "Не удалось загрузить дисциплины", err.Error())
		return
	}

	selected := defaultGame(gameItems)
	if selected == "" {
		selected = "cs2"
	}

	page := NewsFormPageData{
		BasePageData: s.basePageData(r, session, "Новая новость", "news"),
		FormTitle:    "Новая новость",
		SubmitLabel:  "Опубликовать",
		Action:       withAuth("/news", session.Authenticated),
		CancelURL:    withAuth("/news", session.Authenticated),
		Values: NewsFormValues{
			Game:        selected,
			PublishedAt: time.Now().Format("2006-01-02"),
		},
		Errors: map[string]string{},
		Games:  gameItems,
	}
	s.renderPage(w, "news_form", page)
}

func (s *Site) handleNewsCreate(w http.ResponseWriter, r *http.Request) {
	session := sessionFromRequest(r)
	if !s.parseMultipartOrForm(w, r, "новости") {
		return
	}

	input := news.CreateInput{
		Title:       r.FormValue("title"),
		Game:        r.FormValue("game"),
		Summary:     r.FormValue("summary"),
		Body:        r.FormValue("body"),
		Image:       r.FormValue("image"),
		Featured:    r.FormValue("featured") == "on",
		PublishedAt: r.FormValue("publishedAt"),
	}

	uploadedURL, err := s.uploadFormFile(r, "imageFile", "news")
	if err != nil {
		s.renderErrorPage(w, r, http.StatusBadRequest, "Некорректные данные", "Не удалось загрузить изображение новости.")
		return
	}
	if uploadedURL != "" {
		input.Image = uploadedURL
	}

	article, err := s.news.Create(r.Context(), input)
	if err != nil {
		if validation, ok := err.(*apperrors.ValidationError); ok {
			gameItems, _ := s.loadGames(r.Context())
			s.renderPage(w, "news_form", NewsFormPageData{
				BasePageData: s.basePageData(r, session, "Новая новость", "news"),
				FormTitle:    "Новая новость",
				SubmitLabel:  "Опубликовать",
				Action:       withAuth("/news", session.Authenticated),
				CancelURL:    withAuth("/news", session.Authenticated),
				Values:       newsFormValues(input),
				Errors:       validation.Fields,
				Games:        gameItems,
			})
			return
		}
		s.renderDomainError(w, r, err, "Не удалось создать новость")
		return
	}

	http.Redirect(w, r, buildCurrentURL(fmt.Sprintf("/news/%d", article.ID), url.Values{
		"auth":    optionalAuthValue(session),
		"success": {"news-created"},
	}), http.StatusSeeOther)
}

func (s *Site) handleNewsEditForm(w http.ResponseWriter, r *http.Request) {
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

	gameItems, err := s.loadGames(r.Context())
	if err != nil {
		s.renderErrorPage(w, r, http.StatusInternalServerError, "Не удалось загрузить дисциплины", err.Error())
		return
	}

	s.renderPage(w, "news_form", NewsFormPageData{
		BasePageData: s.basePageData(r, session, "Редактирование новости", "news"),
		FormTitle:    "Редактирование новости",
		SubmitLabel:  "Сохранить",
		Action:       withAuth(fmt.Sprintf("/news/%d/edit", article.ID), session.Authenticated),
		CancelURL:    withAuth(fmt.Sprintf("/news/%d", article.ID), session.Authenticated),
		Values: NewsFormValues{
			Title:       article.Title,
			Game:        article.Game,
			Summary:     article.Content,
			Body:        article.Body,
			Image:       article.Image,
			Featured:    article.Featured,
			PublishedAt: article.Date,
		},
		Errors: map[string]string{},
		Games:  gameItems,
	})
}

func (s *Site) handleNewsUpdate(w http.ResponseWriter, r *http.Request) {
	session := sessionFromRequest(r)
	id, ok := news.ParseID(r.PathValue("id"))
	if !ok {
		s.renderErrorPage(w, r, http.StatusNotFound, "Новость не найдена", "Некорректный идентификатор новости.")
		return
	}
	if !s.parseMultipartOrForm(w, r, "новости") {
		return
	}

	input := news.UpdateInput{
		Title:       r.FormValue("title"),
		Game:        r.FormValue("game"),
		Summary:     r.FormValue("summary"),
		Body:        r.FormValue("body"),
		Image:       r.FormValue("image"),
		Featured:    r.FormValue("featured") == "on",
		PublishedAt: r.FormValue("publishedAt"),
	}

	uploadedURL, err := s.uploadFormFile(r, "imageFile", "news")
	if err != nil {
		s.renderErrorPage(w, r, http.StatusBadRequest, "Некорректные данные", "Не удалось загрузить изображение новости.")
		return
	}
	if uploadedURL != "" {
		input.Image = uploadedURL
	}

	article, err := s.news.Update(r.Context(), id, input)
	if err != nil {
		if validation, ok := err.(*apperrors.ValidationError); ok {
			gameItems, _ := s.loadGames(r.Context())
			s.renderPage(w, "news_form", NewsFormPageData{
				BasePageData: s.basePageData(r, session, "Редактирование новости", "news"),
				FormTitle:    "Редактирование новости",
				SubmitLabel:  "Сохранить",
				Action:       withAuth(fmt.Sprintf("/news/%d/edit", id), session.Authenticated),
				CancelURL:    withAuth(fmt.Sprintf("/news/%d", id), session.Authenticated),
				Values:       newsFormValues(news.CreateInput(input)),
				Errors:       validation.Fields,
				Games:        gameItems,
			})
			return
		}
		s.renderDomainError(w, r, err, "Не удалось обновить новость")
		return
	}

	http.Redirect(w, r, buildCurrentURL(fmt.Sprintf("/news/%d", article.ID), url.Values{
		"auth":    optionalAuthValue(session),
		"success": {"news-updated"},
	}), http.StatusSeeOther)
}

func (s *Site) handleNewsDelete(w http.ResponseWriter, r *http.Request) {
	session := sessionFromRequest(r)
	id, ok := news.ParseID(r.PathValue("id"))
	if !ok {
		s.renderErrorPage(w, r, http.StatusNotFound, "Новость не найдена", "Некорректный идентификатор новости.")
		return
	}
	if err := s.news.Delete(r.Context(), id); err != nil {
		s.renderDomainError(w, r, err, "Не удалось удалить новость")
		return
	}
	http.Redirect(w, r, withAuth("/news", session.Authenticated), http.StatusSeeOther)
}

func newsFormValues(input news.CreateInput) NewsFormValues {
	return NewsFormValues{
		Title:       input.Title,
		Game:        input.Game,
		Summary:     input.Summary,
		Body:        input.Body,
		Image:       input.Image,
		Featured:    input.Featured,
		PublishedAt: input.PublishedAt,
	}
}
