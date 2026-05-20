package web

import (
	"fmt"
	"net/http"

	"apelsin-esports/internal/apperrors"
	"apelsin-esports/internal/games"
	"apelsin-esports/internal/teams"
)

func (s *Site) handleTeamsList(w http.ResponseWriter, r *http.Request) {
	session := sessionFromRequest(r)
	game := games.NormalizeSlug(r.URL.Query().Get("game"), true)
	gameItems, err := s.loadGames(r.Context())
	if err != nil {
		s.renderErrorPage(w, r, http.StatusInternalServerError, "Не удалось загрузить дисциплины", err.Error())
		return
	}

	result, err := s.teams.ListPage(r.Context(), teams.ListOptions{
		Game:    game,
		Page:    parsePositiveInt(r.URL.Query().Get("page"), 1),
		PerPage: 20,
	})
	if err != nil {
		s.renderErrorPage(w, r, http.StatusInternalServerError, "Не удалось загрузить команды", err.Error())
		return
	}

	s.renderPage(w, "teams", TeamsPageData{
		BasePageData: s.basePageData(r, session, "Команды", "teams"),
		Items:        result.Items,
		Game:         game,
		Games:        gameItems,
		CreateURL:    withAuth("/teams/add", session.Authenticated),
		CurrentPage:  result.Page,
		TotalPages:   result.TotalPages,
	})
}

func (s *Site) handleTeamDetail(w http.ResponseWriter, r *http.Request) {
	session := sessionFromRequest(r)
	id, ok := teams.ParseID(r.PathValue("id"))
	if !ok {
		s.renderErrorPage(w, r, http.StatusNotFound, "Команда не найдена", "Некорректный идентификатор команды.")
		return
	}
	item, err := s.teams.Get(r.Context(), id)
	if err != nil {
		s.renderDomainError(w, r, err, "Команда не найдена")
		return
	}
	s.renderPage(w, "team_detail", TeamPageData{
		BasePageData: s.basePageData(r, session, item.Name, "teams"),
		Item:         item,
		EditURL:      withAuth(fmt.Sprintf("/teams/%d/edit", item.ID), session.Authenticated),
		DeleteURL:    withAuth(fmt.Sprintf("/teams/%d/delete", item.ID), session.Authenticated),
	})
}

func (s *Site) handleTeamCreateForm(w http.ResponseWriter, r *http.Request) {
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

	s.renderPage(w, "team_form", TeamFormPageData{
		BasePageData: s.basePageData(r, session, "Новая команда", "teams"),
		FormTitle:    "Новая команда",
		SubmitLabel:  "Сохранить",
		Action:       withAuth("/teams", session.Authenticated),
		CancelURL:    withAuth("/teams", session.Authenticated),
		Values:       TeamFormValues{Game: selected},
		Errors:       map[string]string{},
		Games:        gameItems,
	})
}

func (s *Site) handleTeamCreate(w http.ResponseWriter, r *http.Request) {
	session := sessionFromRequest(r)
	if err := r.ParseForm(); err != nil {
		s.renderErrorPage(w, r, http.StatusBadRequest, "Некорректные данные", "Не удалось разобрать форму команды.")
		return
	}
	input := teams.CreateInput{Game: r.FormValue("game"), Name: r.FormValue("name"), Description: r.FormValue("description")}
	item, err := s.teams.Create(r.Context(), input)
	if err != nil {
		if validation, ok := err.(*apperrors.ValidationError); ok {
			gameItems, _ := s.loadGames(r.Context())
			s.renderPage(w, "team_form", TeamFormPageData{
				BasePageData: s.basePageData(r, session, "Новая команда", "teams"),
				FormTitle:    "Новая команда",
				SubmitLabel:  "Сохранить",
				Action:       withAuth("/teams", session.Authenticated),
				CancelURL:    withAuth("/teams", session.Authenticated),
				Values:       TeamFormValues{Game: input.Game, Name: input.Name, Description: input.Description},
				Errors:       validation.Fields,
				Games:        gameItems,
			})
			return
		}
		s.renderDomainError(w, r, err, "Не удалось создать команду")
		return
	}
	http.Redirect(w, r, withAuth(fmt.Sprintf("/teams/%d", item.ID), session.Authenticated), http.StatusSeeOther)
}

func (s *Site) handleTeamEditForm(w http.ResponseWriter, r *http.Request) {
	session := sessionFromRequest(r)
	id, ok := teams.ParseID(r.PathValue("id"))
	if !ok {
		s.renderErrorPage(w, r, http.StatusNotFound, "Команда не найдена", "Некорректный идентификатор команды.")
		return
	}
	item, err := s.teams.Get(r.Context(), id)
	if err != nil {
		s.renderDomainError(w, r, err, "Команда не найдена")
		return
	}
	gameItems, err := s.loadGames(r.Context())
	if err != nil {
		s.renderErrorPage(w, r, http.StatusInternalServerError, "Не удалось загрузить дисциплины", err.Error())
		return
	}
	s.renderPage(w, "team_form", TeamFormPageData{
		BasePageData: s.basePageData(r, session, "Редактирование команды", "teams"),
		FormTitle:    "Редактирование команды",
		SubmitLabel:  "Сохранить",
		Action:       withAuth(fmt.Sprintf("/teams/%d/edit", item.ID), session.Authenticated),
		CancelURL:    withAuth(fmt.Sprintf("/teams/%d", item.ID), session.Authenticated),
		Values:       TeamFormValues{Game: item.Game, Name: item.Name, Description: item.Description},
		Errors:       map[string]string{},
		Games:        gameItems,
	})
}

func (s *Site) handleTeamUpdate(w http.ResponseWriter, r *http.Request) {
	session := sessionFromRequest(r)
	id, ok := teams.ParseID(r.PathValue("id"))
	if !ok {
		s.renderErrorPage(w, r, http.StatusNotFound, "Команда не найдена", "Некорректный идентификатор команды.")
		return
	}
	if err := r.ParseForm(); err != nil {
		s.renderErrorPage(w, r, http.StatusBadRequest, "Некорректные данные", "Не удалось разобрать форму команды.")
		return
	}
	input := teams.UpdateInput{Game: r.FormValue("game"), Name: r.FormValue("name"), Description: r.FormValue("description")}
	item, err := s.teams.Update(r.Context(), id, input)
	if err != nil {
		if validation, ok := err.(*apperrors.ValidationError); ok {
			gameItems, _ := s.loadGames(r.Context())
			s.renderPage(w, "team_form", TeamFormPageData{
				BasePageData: s.basePageData(r, session, "Редактирование команды", "teams"),
				FormTitle:    "Редактирование команды",
				SubmitLabel:  "Сохранить",
				Action:       withAuth(fmt.Sprintf("/teams/%d/edit", id), session.Authenticated),
				CancelURL:    withAuth(fmt.Sprintf("/teams/%d", id), session.Authenticated),
				Values:       TeamFormValues{Game: input.Game, Name: input.Name, Description: input.Description},
				Errors:       validation.Fields,
				Games:        gameItems,
			})
			return
		}
		s.renderDomainError(w, r, err, "Не удалось обновить команду")
		return
	}
	http.Redirect(w, r, withAuth(fmt.Sprintf("/teams/%d", item.ID), session.Authenticated), http.StatusSeeOther)
}

func (s *Site) handleTeamDelete(w http.ResponseWriter, r *http.Request) {
	session := sessionFromRequest(r)
	id, ok := teams.ParseID(r.PathValue("id"))
	if !ok {
		s.renderErrorPage(w, r, http.StatusNotFound, "Команда не найдена", "Некорректный идентификатор команды.")
		return
	}
	if err := s.teams.Delete(r.Context(), id); err != nil {
		s.renderDomainError(w, r, err, "Не удалось удалить команду")
		return
	}
	http.Redirect(w, r, withAuth("/teams", session.Authenticated), http.StatusSeeOther)
}
