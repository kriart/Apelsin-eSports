package web

import (
	"fmt"
	"net/http"

	"apelsin-esports/internal/apperrors"
	"apelsin-esports/internal/games"
	"apelsin-esports/internal/players"
)

func (s *Site) handlePlayersList(w http.ResponseWriter, r *http.Request) {
	session := sessionFromRequest(r)
	game := games.NormalizeSlug(r.URL.Query().Get("game"), true)
	gameItems, err := s.loadGames(r.Context())
	if err != nil {
		s.renderErrorPage(w, r, http.StatusInternalServerError, "Не удалось загрузить дисциплины", err.Error())
		return
	}

	result, err := s.players.ListPage(r.Context(), players.ListOptions{
		Game:    game,
		Page:    parsePositiveInt(r.URL.Query().Get("page"), 1),
		PerPage: 20,
	})
	if err != nil {
		s.renderErrorPage(w, r, http.StatusInternalServerError, "Не удалось загрузить игроков", err.Error())
		return
	}
	teamItems, _ := s.teams.List(r.Context(), "all")
	s.renderPage(w, "players", PlayersPageData{
		BasePageData: s.basePageData(r, session, "Игроки", "players"),
		Items:        result.Items,
		Game:         game,
		Games:        gameItems,
		CreateURL:    withAuth("/players/add", session.Authenticated),
		CurrentPage:  result.Page,
		TotalPages:   result.TotalPages,
		Teams:        teamItems,
	})
}

func (s *Site) handlePlayerDetail(w http.ResponseWriter, r *http.Request) {
	session := sessionFromRequest(r)
	id, ok := players.ParseID(r.PathValue("id"))
	if !ok {
		s.renderErrorPage(w, r, http.StatusNotFound, "Игрок не найден", "Некорректный идентификатор игрока.")
		return
	}
	item, err := s.players.Get(r.Context(), id)
	if err != nil {
		s.renderDomainError(w, r, err, "Игрок не найден")
		return
	}
	s.renderPage(w, "player_detail", PlayerPageData{
		BasePageData: s.basePageData(r, session, item.Nickname, "players"),
		Item:         item,
		EditURL:      withAuth(fmt.Sprintf("/players/%d/edit", item.ID), session.Authenticated),
		DeleteURL:    withAuth(fmt.Sprintf("/players/%d/delete", item.ID), session.Authenticated),
	})
}

func (s *Site) handlePlayerCreateForm(w http.ResponseWriter, r *http.Request) {
	session := sessionFromRequest(r)
	teamItems, _ := s.teams.List(r.Context(), "all")
	s.renderPage(w, "player_form", PlayerFormPageData{
		BasePageData: s.basePageData(r, session, "Новый игрок", "players"),
		FormTitle:    "Новый игрок",
		SubmitLabel:  "Сохранить",
		Action:       withAuth("/players", session.Authenticated),
		CancelURL:    withAuth("/players", session.Authenticated),
		Values:       PlayerFormValues{},
		Errors:       map[string]string{},
		Teams:        teamItems,
	})
}

func (s *Site) handlePlayerCreate(w http.ResponseWriter, r *http.Request) {
	session := sessionFromRequest(r)
	if !s.parseMultipartOrForm(w, r, "игрока") {
		return
	}
	input := players.CreateInput{
		TeamID:   parsePositiveInt(r.FormValue("teamId"), 0),
		Name:     r.FormValue("name"),
		Nickname: r.FormValue("nickname"),
		Rating:   r.FormValue("rating"),
		Photo:    r.FormValue("photo"),
	}
	uploadedURL, err := s.uploadFormFile(r, "photoFile", "players")
	if err != nil {
		s.renderErrorPage(w, r, http.StatusBadRequest, "Некорректные данные", "Не удалось загрузить фото игрока.")
		return
	}
	if uploadedURL != "" {
		input.Photo = uploadedURL
	}
	item, err := s.players.Create(r.Context(), input)
	if err != nil {
		if validation, ok := err.(*apperrors.ValidationError); ok {
			teamItems, _ := s.teams.List(r.Context(), "all")
			s.renderPage(w, "player_form", PlayerFormPageData{
				BasePageData: s.basePageData(r, session, "Новый игрок", "players"),
				FormTitle:    "Новый игрок",
				SubmitLabel:  "Сохранить",
				Action:       withAuth("/players", session.Authenticated),
				CancelURL:    withAuth("/players", session.Authenticated),
				Values:       PlayerFormValues{TeamID: input.TeamID, Name: input.Name, Nickname: input.Nickname, Rating: input.Rating, Photo: input.Photo},
				Errors:       validation.Fields,
				Teams:        teamItems,
			})
			return
		}
		s.renderDomainError(w, r, err, "Не удалось создать игрока")
		return
	}
	http.Redirect(w, r, withAuth(fmt.Sprintf("/players/%d", item.ID), session.Authenticated), http.StatusSeeOther)
}

func (s *Site) handlePlayerEditForm(w http.ResponseWriter, r *http.Request) {
	session := sessionFromRequest(r)
	id, ok := players.ParseID(r.PathValue("id"))
	if !ok {
		s.renderErrorPage(w, r, http.StatusNotFound, "Игрок не найден", "Некорректный идентификатор игрока.")
		return
	}
	item, err := s.players.Get(r.Context(), id)
	if err != nil {
		s.renderDomainError(w, r, err, "Игрок не найден")
		return
	}
	teamItems, _ := s.teams.List(r.Context(), "all")
	s.renderPage(w, "player_form", PlayerFormPageData{
		BasePageData: s.basePageData(r, session, "Редактирование игрока", "players"),
		FormTitle:    "Редактирование игрока",
		SubmitLabel:  "Сохранить",
		Action:       withAuth(fmt.Sprintf("/players/%d/edit", item.ID), session.Authenticated),
		CancelURL:    withAuth(fmt.Sprintf("/players/%d", item.ID), session.Authenticated),
		Values:       PlayerFormValues{TeamID: item.TeamID, Name: item.Name, Nickname: item.Nickname, Rating: fmt.Sprint(item.Rating), Photo: item.Photo},
		Errors:       map[string]string{},
		Teams:        teamItems,
	})
}

func (s *Site) handlePlayerUpdate(w http.ResponseWriter, r *http.Request) {
	session := sessionFromRequest(r)
	id, ok := players.ParseID(r.PathValue("id"))
	if !ok {
		s.renderErrorPage(w, r, http.StatusNotFound, "Игрок не найден", "Некорректный идентификатор игрока.")
		return
	}
	if !s.parseMultipartOrForm(w, r, "игрока") {
		return
	}
	input := players.UpdateInput{
		TeamID:   parsePositiveInt(r.FormValue("teamId"), 0),
		Name:     r.FormValue("name"),
		Nickname: r.FormValue("nickname"),
		Rating:   r.FormValue("rating"),
		Photo:    r.FormValue("photo"),
	}
	uploadedURL, err := s.uploadFormFile(r, "photoFile", "players")
	if err != nil {
		s.renderErrorPage(w, r, http.StatusBadRequest, "Некорректные данные", "Не удалось загрузить фото игрока.")
		return
	}
	if uploadedURL != "" {
		input.Photo = uploadedURL
	}
	item, err := s.players.Update(r.Context(), id, input)
	if err != nil {
		if validation, ok := err.(*apperrors.ValidationError); ok {
			teamItems, _ := s.teams.List(r.Context(), "all")
			s.renderPage(w, "player_form", PlayerFormPageData{
				BasePageData: s.basePageData(r, session, "Редактирование игрока", "players"),
				FormTitle:    "Редактирование игрока",
				SubmitLabel:  "Сохранить",
				Action:       withAuth(fmt.Sprintf("/players/%d/edit", id), session.Authenticated),
				CancelURL:    withAuth(fmt.Sprintf("/players/%d", id), session.Authenticated),
				Values:       PlayerFormValues{TeamID: input.TeamID, Name: input.Name, Nickname: input.Nickname, Rating: input.Rating, Photo: input.Photo},
				Errors:       validation.Fields,
				Teams:        teamItems,
			})
			return
		}
		s.renderDomainError(w, r, err, "Не удалось обновить игрока")
		return
	}
	http.Redirect(w, r, withAuth(fmt.Sprintf("/players/%d", item.ID), session.Authenticated), http.StatusSeeOther)
}

func (s *Site) handlePlayerDelete(w http.ResponseWriter, r *http.Request) {
	session := sessionFromRequest(r)
	id, ok := players.ParseID(r.PathValue("id"))
	if !ok {
		s.renderErrorPage(w, r, http.StatusNotFound, "Игрок не найден", "Некорректный идентификатор игрока.")
		return
	}
	if err := s.players.Delete(r.Context(), id); err != nil {
		s.renderDomainError(w, r, err, "Не удалось удалить игрока")
		return
	}
	http.Redirect(w, r, withAuth("/players", session.Authenticated), http.StatusSeeOther)
}
