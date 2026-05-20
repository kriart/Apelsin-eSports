package web

import (
	"fmt"
	"net/http"

	"apelsin-esports/internal/apperrors"
	"apelsin-esports/internal/games"
)

func (s *Site) handleGamesList(w http.ResponseWriter, r *http.Request) {
	session := sessionFromRequest(r)
	result, err := s.games.ListPage(r.Context(), games.ListOptions{
		Page:    parsePositiveInt(r.URL.Query().Get("page"), 1),
		PerPage: 20,
	})
	if err != nil {
		s.renderErrorPage(w, r, http.StatusInternalServerError, "Не удалось загрузить дисциплины", err.Error())
		return
	}

	s.renderPage(w, "games", GamesPageData{
		BasePageData: s.basePageData(r, session, "Дисциплины", "games"),
		Items:        result.Items,
		CreateURL:    withAuth("/games/add", session.Authenticated),
		CurrentPage:  result.Page,
		TotalPages:   result.TotalPages,
	})
}

func (s *Site) handleGameDetail(w http.ResponseWriter, r *http.Request) {
	session := sessionFromRequest(r)
	id, ok := games.ParseID(r.PathValue("id"))
	if !ok {
		s.renderErrorPage(w, r, http.StatusNotFound, "Дисциплина не найдена", "Некорректный идентификатор дисциплины.")
		return
	}

	item, err := s.games.Get(r.Context(), id)
	if err != nil {
		s.renderDomainError(w, r, err, "Дисциплина не найдена")
		return
	}

	s.renderPage(w, "game_detail", GamePageData{
		BasePageData: s.basePageData(r, session, item.Name, "games"),
		Item:         item,
		EditURL:      withAuth(fmt.Sprintf("/games/%d/edit", item.ID), session.Authenticated),
		DeleteURL:    withAuth(fmt.Sprintf("/games/%d/delete", item.ID), session.Authenticated),
	})
}

func (s *Site) handleGameCreateForm(w http.ResponseWriter, r *http.Request) {
	session := sessionFromRequest(r)
	s.renderPage(w, "game_form", GameFormPageData{
		BasePageData: s.basePageData(r, session, "Новая дисциплина", "games"),
		FormTitle:    "Новая дисциплина",
		SubmitLabel:  "Сохранить",
		Action:       withAuth("/games", session.Authenticated),
		CancelURL:    withAuth("/games", session.Authenticated),
		Values:       GameFormValues{},
		Errors:       map[string]string{},
	})
}

func (s *Site) handleGameCreate(w http.ResponseWriter, r *http.Request) {
	session := sessionFromRequest(r)
	if err := r.ParseForm(); err != nil {
		s.renderErrorPage(w, r, http.StatusBadRequest, "Некорректные данные", "Не удалось разобрать форму дисциплины.")
		return
	}

	input := games.CreateInput{
		Name: r.FormValue("name"),
		Slug: r.FormValue("slug"),
	}
	item, err := s.games.Create(r.Context(), input)
	if err != nil {
		if validation, ok := err.(*apperrors.ValidationError); ok {
			s.renderPage(w, "game_form", GameFormPageData{
				BasePageData: s.basePageData(r, session, "Новая дисциплина", "games"),
				FormTitle:    "Новая дисциплина",
				SubmitLabel:  "Сохранить",
				Action:       withAuth("/games", session.Authenticated),
				CancelURL:    withAuth("/games", session.Authenticated),
				Values:       GameFormValues{Name: input.Name, Slug: input.Slug},
				Errors:       validation.Fields,
			})
			return
		}
		s.renderDomainError(w, r, err, "Не удалось создать дисциплину")
		return
	}

	http.Redirect(w, r, withAuth(fmt.Sprintf("/games/%d", item.ID), session.Authenticated), http.StatusSeeOther)
}

func (s *Site) handleGameEditForm(w http.ResponseWriter, r *http.Request) {
	session := sessionFromRequest(r)
	id, ok := games.ParseID(r.PathValue("id"))
	if !ok {
		s.renderErrorPage(w, r, http.StatusNotFound, "Дисциплина не найдена", "Некорректный идентификатор дисциплины.")
		return
	}

	item, err := s.games.Get(r.Context(), id)
	if err != nil {
		s.renderDomainError(w, r, err, "Дисциплина не найдена")
		return
	}

	s.renderPage(w, "game_form", GameFormPageData{
		BasePageData: s.basePageData(r, session, "Редактирование дисциплины", "games"),
		FormTitle:    "Редактирование дисциплины",
		SubmitLabel:  "Сохранить",
		Action:       withAuth(fmt.Sprintf("/games/%d/edit", item.ID), session.Authenticated),
		CancelURL:    withAuth(fmt.Sprintf("/games/%d", item.ID), session.Authenticated),
		Values:       GameFormValues{Name: item.Name, Slug: item.Slug},
		Errors:       map[string]string{},
	})
}

func (s *Site) handleGameUpdate(w http.ResponseWriter, r *http.Request) {
	session := sessionFromRequest(r)
	id, ok := games.ParseID(r.PathValue("id"))
	if !ok {
		s.renderErrorPage(w, r, http.StatusNotFound, "Дисциплина не найдена", "Некорректный идентификатор дисциплины.")
		return
	}
	if err := r.ParseForm(); err != nil {
		s.renderErrorPage(w, r, http.StatusBadRequest, "Некорректные данные", "Не удалось разобрать форму дисциплины.")
		return
	}

	input := games.UpdateInput{
		Name: r.FormValue("name"),
		Slug: r.FormValue("slug"),
	}
	item, err := s.games.Update(r.Context(), id, input)
	if err != nil {
		if validation, ok := err.(*apperrors.ValidationError); ok {
			s.renderPage(w, "game_form", GameFormPageData{
				BasePageData: s.basePageData(r, session, "Редактирование дисциплины", "games"),
				FormTitle:    "Редактирование дисциплины",
				SubmitLabel:  "Сохранить",
				Action:       withAuth(fmt.Sprintf("/games/%d/edit", id), session.Authenticated),
				CancelURL:    withAuth(fmt.Sprintf("/games/%d", id), session.Authenticated),
				Values:       GameFormValues{Name: input.Name, Slug: input.Slug},
				Errors:       validation.Fields,
			})
			return
		}
		s.renderDomainError(w, r, err, "Не удалось обновить дисциплину")
		return
	}

	http.Redirect(w, r, withAuth(fmt.Sprintf("/games/%d", item.ID), session.Authenticated), http.StatusSeeOther)
}

func (s *Site) handleGameDelete(w http.ResponseWriter, r *http.Request) {
	session := sessionFromRequest(r)
	id, ok := games.ParseID(r.PathValue("id"))
	if !ok {
		s.renderErrorPage(w, r, http.StatusNotFound, "Дисциплина не найдена", "Некорректный идентификатор дисциплины.")
		return
	}
	if err := s.games.Delete(r.Context(), id); err != nil {
		s.renderDomainError(w, r, err, "Не удалось удалить дисциплину")
		return
	}
	http.Redirect(w, r, withAuth("/games", session.Authenticated), http.StatusSeeOther)
}
