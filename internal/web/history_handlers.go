package web

import (
	"fmt"
	"net/http"

	"apelsin-esports/internal/apperrors"
	"apelsin-esports/internal/history"
)

func (s *Site) handleHistoryCreateForm(w http.ResponseWriter, r *http.Request) {
	session := sessionFromRequest(r)
	s.renderPage(w, "history_form", HistoryFormPageData{
		BasePageData: s.basePageData(r, session, "Новое событие истории", "history"),
		FormTitle:    "Новое событие истории",
		SubmitLabel:  "Сохранить",
		Action:       withAuth("/history", session.Authenticated),
		CancelURL:    withAuth("/history", session.Authenticated),
		Values:       HistoryFormValues{},
		Errors:       map[string]string{},
	})
}

func (s *Site) handleHistoryCreate(w http.ResponseWriter, r *http.Request) {
	session := sessionFromRequest(r)
	if err := r.ParseForm(); err != nil {
		s.renderErrorPage(w, r, http.StatusBadRequest, "Некорректные данные", "Не удалось разобрать форму истории.")
		return
	}
	input := history.CreateInput{Title: r.FormValue("title"), Description: r.FormValue("description"), EventYear: r.FormValue("eventYear")}
	item, err := s.history.Create(r.Context(), input)
	if err != nil {
		if validation, ok := err.(*apperrors.ValidationError); ok {
			s.renderPage(w, "history_form", HistoryFormPageData{
				BasePageData: s.basePageData(r, session, "Новое событие истории", "history"),
				FormTitle:    "Новое событие истории",
				SubmitLabel:  "Сохранить",
				Action:       withAuth("/history", session.Authenticated),
				CancelURL:    withAuth("/history", session.Authenticated),
				Values:       HistoryFormValues{Title: input.Title, Description: input.Description, EventYear: input.EventYear},
				Errors:       validation.Fields,
			})
			return
		}
		s.renderDomainError(w, r, err, "Не удалось создать событие истории")
		return
	}
	http.Redirect(w, r, withAuth(fmt.Sprintf("/history/%d", item.ID), session.Authenticated), http.StatusSeeOther)
}

func (s *Site) handleHistoryDetail(w http.ResponseWriter, r *http.Request) {
	session := sessionFromRequest(r)
	id, ok := history.ParseID(r.PathValue("id"))
	if !ok {
		s.renderErrorPage(w, r, http.StatusNotFound, "Событие истории не найдено", "Некорректный идентификатор события.")
		return
	}
	item, err := s.history.Get(r.Context(), id)
	if err != nil {
		s.renderDomainError(w, r, err, "Событие истории не найдено")
		return
	}
	s.renderPage(w, "history_detail", HistoryDetailPageData{
		BasePageData: s.basePageData(r, session, item.Title, "history"),
		Item:         item,
		EditURL:      withAuth(fmt.Sprintf("/history/%d/edit", item.ID), session.Authenticated),
		DeleteURL:    withAuth(fmt.Sprintf("/history/%d/delete", item.ID), session.Authenticated),
	})
}

func (s *Site) handleHistoryEditForm(w http.ResponseWriter, r *http.Request) {
	session := sessionFromRequest(r)
	id, ok := history.ParseID(r.PathValue("id"))
	if !ok {
		s.renderErrorPage(w, r, http.StatusNotFound, "Событие истории не найдено", "Некорректный идентификатор события.")
		return
	}
	item, err := s.history.Get(r.Context(), id)
	if err != nil {
		s.renderDomainError(w, r, err, "Событие истории не найдено")
		return
	}
	s.renderPage(w, "history_form", HistoryFormPageData{
		BasePageData: s.basePageData(r, session, "Редактирование события", "history"),
		FormTitle:    "Редактирование события",
		SubmitLabel:  "Сохранить",
		Action:       withAuth(fmt.Sprintf("/history/%d/edit", item.ID), session.Authenticated),
		CancelURL:    withAuth(fmt.Sprintf("/history/%d", item.ID), session.Authenticated),
		Values:       HistoryFormValues{Title: item.Title, Description: item.Event, EventYear: item.Date},
		Errors:       map[string]string{},
	})
}

func (s *Site) handleHistoryUpdate(w http.ResponseWriter, r *http.Request) {
	session := sessionFromRequest(r)
	id, ok := history.ParseID(r.PathValue("id"))
	if !ok {
		s.renderErrorPage(w, r, http.StatusNotFound, "Событие истории не найдено", "Некорректный идентификатор события.")
		return
	}
	if err := r.ParseForm(); err != nil {
		s.renderErrorPage(w, r, http.StatusBadRequest, "Некорректные данные", "Не удалось разобрать форму истории.")
		return
	}
	input := history.UpdateInput{Title: r.FormValue("title"), Description: r.FormValue("description"), EventYear: r.FormValue("eventYear")}
	item, err := s.history.Update(r.Context(), id, input)
	if err != nil {
		if validation, ok := err.(*apperrors.ValidationError); ok {
			s.renderPage(w, "history_form", HistoryFormPageData{
				BasePageData: s.basePageData(r, session, "Редактирование события", "history"),
				FormTitle:    "Редактирование события",
				SubmitLabel:  "Сохранить",
				Action:       withAuth(fmt.Sprintf("/history/%d/edit", id), session.Authenticated),
				CancelURL:    withAuth(fmt.Sprintf("/history/%d", id), session.Authenticated),
				Values:       HistoryFormValues{Title: input.Title, Description: input.Description, EventYear: input.EventYear},
				Errors:       validation.Fields,
			})
			return
		}
		s.renderDomainError(w, r, err, "Не удалось обновить событие истории")
		return
	}
	http.Redirect(w, r, withAuth(fmt.Sprintf("/history/%d", item.ID), session.Authenticated), http.StatusSeeOther)
}

func (s *Site) handleHistoryDelete(w http.ResponseWriter, r *http.Request) {
	session := sessionFromRequest(r)
	id, ok := history.ParseID(r.PathValue("id"))
	if !ok {
		s.renderErrorPage(w, r, http.StatusNotFound, "Событие истории не найдено", "Некорректный идентификатор события.")
		return
	}
	if err := s.history.Delete(r.Context(), id); err != nil {
		s.renderDomainError(w, r, err, "Не удалось удалить событие истории")
		return
	}
	http.Redirect(w, r, withAuth("/history", session.Authenticated), http.StatusSeeOther)
}
