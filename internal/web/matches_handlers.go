package web

import (
	"fmt"
	"net/http"

	"apelsin-esports/internal/apperrors"
	"apelsin-esports/internal/games"
	"apelsin-esports/internal/matches"
)

func (s *Site) handleMatchesList(w http.ResponseWriter, r *http.Request) {
	session := sessionFromRequest(r)
	game := games.NormalizeSlug(r.URL.Query().Get("game"), true)
	status := r.URL.Query().Get("status")
	gameItems, err := s.loadGames(r.Context())
	if err != nil {
		s.renderErrorPage(w, r, http.StatusInternalServerError, "Не удалось загрузить дисциплины", err.Error())
		return
	}

	result, err := s.matches.ListPage(r.Context(), matches.ListOptions{
		Game:    game,
		Status:  status,
		Page:    parsePositiveInt(r.URL.Query().Get("page"), 1),
		PerPage: 20,
	})
	if err != nil {
		s.renderErrorPage(w, r, http.StatusInternalServerError, "Не удалось загрузить матчи", err.Error())
		return
	}
	s.renderPage(w, "matches", MatchesPageData{
		BasePageData: s.basePageData(r, session, "Матчи", "matches"),
		Items:        result.Items,
		Game:         game,
		Status:       status,
		Games:        gameItems,
		CreateURL:    withAuth("/matches/add", session.Authenticated),
		CurrentPage:  result.Page,
		TotalPages:   result.TotalPages,
	})
}

func (s *Site) handleMatchDetail(w http.ResponseWriter, r *http.Request) {
	session := sessionFromRequest(r)
	id, ok := matches.ParseID(r.PathValue("id"))
	if !ok {
		s.renderErrorPage(w, r, http.StatusNotFound, "Матч не найден", "Некорректный идентификатор матча.")
		return
	}
	item, err := s.matches.Get(r.Context(), id)
	if err != nil {
		s.renderDomainError(w, r, err, "Матч не найден")
		return
	}
	s.renderPage(w, "match_detail", MatchPageData{
		BasePageData: s.basePageData(r, session, fmt.Sprintf("Матч против %s", item.Opponent), "matches"),
		Item:         item,
		EditURL:      withAuth(fmt.Sprintf("/matches/%d/edit", item.ID), session.Authenticated),
		DeleteURL:    withAuth(fmt.Sprintf("/matches/%d/delete", item.ID), session.Authenticated),
	})
}

func (s *Site) handleMatchCreateForm(w http.ResponseWriter, r *http.Request) {
	session := sessionFromRequest(r)
	teamItems, _ := s.teams.List(r.Context(), "all")
	s.renderPage(w, "match_form", MatchFormPageData{
		BasePageData: s.basePageData(r, session, "Новый матч", "matches"),
		FormTitle:    "Новый матч",
		SubmitLabel:  "Сохранить",
		Action:       withAuth("/matches", session.Authenticated),
		CancelURL:    withAuth("/matches", session.Authenticated),
		Values:       MatchFormValues{Status: "upcoming"},
		Errors:       map[string]string{},
		Teams:        teamItems,
	})
}

func (s *Site) handleMatchCreate(w http.ResponseWriter, r *http.Request) {
	session := sessionFromRequest(r)
	if err := r.ParseForm(); err != nil {
		s.renderErrorPage(w, r, http.StatusBadRequest, "Некорректные данные", "Не удалось разобрать форму матча.")
		return
	}
	input := matches.CreateInput{
		TeamID:   parsePositiveInt(r.FormValue("teamId"), 0),
		Opponent: r.FormValue("opponent"),
		Event:    r.FormValue("event"),
		Date:     r.FormValue("date"),
		Status:   r.FormValue("status"),
		Score:    r.FormValue("score"),
	}
	item, err := s.matches.Create(r.Context(), input)
	if err != nil {
		if validation, ok := err.(*apperrors.ValidationError); ok {
			teamItems, _ := s.teams.List(r.Context(), "all")
			s.renderPage(w, "match_form", MatchFormPageData{
				BasePageData: s.basePageData(r, session, "Новый матч", "matches"),
				FormTitle:    "Новый матч",
				SubmitLabel:  "Сохранить",
				Action:       withAuth("/matches", session.Authenticated),
				CancelURL:    withAuth("/matches", session.Authenticated),
				Values:       MatchFormValues{TeamID: input.TeamID, Opponent: input.Opponent, Event: input.Event, Date: input.Date, Status: input.Status, Score: input.Score},
				Errors:       validation.Fields,
				Teams:        teamItems,
			})
			return
		}
		s.renderDomainError(w, r, err, "Не удалось создать матч")
		return
	}
	http.Redirect(w, r, withAuth(fmt.Sprintf("/matches/%d", item.ID), session.Authenticated), http.StatusSeeOther)
}

func (s *Site) handleMatchEditForm(w http.ResponseWriter, r *http.Request) {
	session := sessionFromRequest(r)
	id, ok := matches.ParseID(r.PathValue("id"))
	if !ok {
		s.renderErrorPage(w, r, http.StatusNotFound, "Матч не найден", "Некорректный идентификатор матча.")
		return
	}
	item, err := s.matches.Get(r.Context(), id)
	if err != nil {
		s.renderDomainError(w, r, err, "Матч не найден")
		return
	}
	teamItems, _ := s.teams.List(r.Context(), "all")
	s.renderPage(w, "match_form", MatchFormPageData{
		BasePageData: s.basePageData(r, session, "Редактирование матча", "matches"),
		FormTitle:    "Редактирование матча",
		SubmitLabel:  "Сохранить",
		Action:       withAuth(fmt.Sprintf("/matches/%d/edit", item.ID), session.Authenticated),
		CancelURL:    withAuth(fmt.Sprintf("/matches/%d", item.ID), session.Authenticated),
		Values:       MatchFormValues{TeamID: item.TeamID, Opponent: item.Opponent, Event: item.Event, Date: item.Date, Status: item.Status, Score: item.Score},
		Errors:       map[string]string{},
		Teams:        teamItems,
	})
}

func (s *Site) handleMatchUpdate(w http.ResponseWriter, r *http.Request) {
	session := sessionFromRequest(r)
	id, ok := matches.ParseID(r.PathValue("id"))
	if !ok {
		s.renderErrorPage(w, r, http.StatusNotFound, "Матч не найден", "Некорректный идентификатор матча.")
		return
	}
	if err := r.ParseForm(); err != nil {
		s.renderErrorPage(w, r, http.StatusBadRequest, "Некорректные данные", "Не удалось разобрать форму матча.")
		return
	}
	input := matches.UpdateInput{
		TeamID:   parsePositiveInt(r.FormValue("teamId"), 0),
		Opponent: r.FormValue("opponent"),
		Event:    r.FormValue("event"),
		Date:     r.FormValue("date"),
		Status:   r.FormValue("status"),
		Score:    r.FormValue("score"),
	}
	item, err := s.matches.Update(r.Context(), id, input)
	if err != nil {
		if validation, ok := err.(*apperrors.ValidationError); ok {
			teamItems, _ := s.teams.List(r.Context(), "all")
			s.renderPage(w, "match_form", MatchFormPageData{
				BasePageData: s.basePageData(r, session, "Редактирование матча", "matches"),
				FormTitle:    "Редактирование матча",
				SubmitLabel:  "Сохранить",
				Action:       withAuth(fmt.Sprintf("/matches/%d/edit", id), session.Authenticated),
				CancelURL:    withAuth(fmt.Sprintf("/matches/%d", id), session.Authenticated),
				Values:       MatchFormValues{TeamID: input.TeamID, Opponent: input.Opponent, Event: input.Event, Date: input.Date, Status: input.Status, Score: input.Score},
				Errors:       validation.Fields,
				Teams:        teamItems,
			})
			return
		}
		s.renderDomainError(w, r, err, "Не удалось обновить матч")
		return
	}
	http.Redirect(w, r, withAuth(fmt.Sprintf("/matches/%d", item.ID), session.Authenticated), http.StatusSeeOther)
}

func (s *Site) handleMatchDelete(w http.ResponseWriter, r *http.Request) {
	session := sessionFromRequest(r)
	id, ok := matches.ParseID(r.PathValue("id"))
	if !ok {
		s.renderErrorPage(w, r, http.StatusNotFound, "Матч не найден", "Некорректный идентификатор матча.")
		return
	}
	if err := s.matches.Delete(r.Context(), id); err != nil {
		s.renderDomainError(w, r, err, "Не удалось удалить матч")
		return
	}
	http.Redirect(w, r, withAuth("/matches", session.Authenticated), http.StatusSeeOther)
}
