package web

import (
	"bytes"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strings"

	"apelsin-esports/internal/apperrors"
	"apelsin-esports/internal/domain"
	"apelsin-esports/internal/games"
	"apelsin-esports/internal/news"
)

func (s *Site) handleHome(w http.ResponseWriter, r *http.Request) {
	session := sessionFromRequest(r)
	game := games.NormalizeSlug(r.URL.Query().Get("game"), true)
	gameItems, err := s.loadGames(r.Context())
	if err != nil {
		s.renderErrorPage(w, r, http.StatusInternalServerError, "Не удалось загрузить дисциплины", err.Error())
		return
	}

	featured, err := s.news.ListFeatured(r.Context(), 5)
	if err != nil {
		s.renderErrorPage(w, r, http.StatusInternalServerError, "Не удалось загрузить новости", err.Error())
		return
	}
	items, err := s.news.List(r.Context(), game)
	if err != nil {
		s.renderErrorPage(w, r, http.StatusInternalServerError, "Не удалось загрузить новости", err.Error())
		return
	}

	page := HomePageData{
		BasePageData: s.basePageData(r, session, "Главная", "home"),
		Featured:     featured,
		News:         items,
		Game:         game,
		Games:        gameItems,
	}
	s.renderPage(w, "home", page)
}

func (s *Site) handleNewsList(w http.ResponseWriter, r *http.Request) {
	session := sessionFromRequest(r)
	game := games.NormalizeSlug(r.URL.Query().Get("game"), true)
	gameItems, err := s.loadGames(r.Context())
	if err != nil {
		s.renderErrorPage(w, r, http.StatusInternalServerError, "Не удалось загрузить дисциплины", err.Error())
		return
	}

	result, err := s.news.ListPage(r.Context(), news.ListOptions{
		Game:    game,
		Page:    parsePositiveInt(r.URL.Query().Get("page"), 1),
		PerPage: 12,
	})
	if err != nil {
		s.renderErrorPage(w, r, http.StatusInternalServerError, "Не удалось загрузить новости", err.Error())
		return
	}

	page := NewsListPageData{
		BasePageData: s.basePageData(r, session, "Новости", "news"),
		News:         result.Items,
		Game:         game,
		Games:        gameItems,
		CreateURL:    withAuth("/news/add", session.Authenticated),
		CurrentPage:  result.Page,
		TotalPages:   result.TotalPages,
	}
	s.renderPage(w, "news", page)
}

func (s *Site) handleNewsDetail(w http.ResponseWriter, r *http.Request) {
	session := sessionFromRequest(r)
	id, ok := news.ParseID(r.PathValue("id"))
	if !ok {
		s.renderErrorPage(w, r, http.StatusNotFound, "Новость не найдена", "Ссылка на новость некорректна.")
		return
	}

	article, err := s.news.Get(r.Context(), id)
	if err != nil {
		s.renderDomainError(w, r, err, "Новость не найдена")
		return
	}
	commentItems, err := s.comments.ListByArticle(r.Context(), article.ID)
	if err != nil {
		s.renderErrorPage(w, r, http.StatusInternalServerError, "Не удалось загрузить комментарии", err.Error())
		return
	}

	page := ArticlePageData{
		BasePageData:     s.basePageData(r, session, article.Title, "news"),
		Article:          article,
		Comments:         commentItems,
		AddCommentURL:    withAuth(fmt.Sprintf("/news/%d/comments/add", article.ID), session.Authenticated),
		CommentEventsURL: withAuth(fmt.Sprintf("/news/%d/comments/events", article.ID), session.Authenticated),
		EditURL:          withAuth(fmt.Sprintf("/news/%d/edit", article.ID), session.Authenticated),
		DeleteURL:        withAuth(fmt.Sprintf("/news/%d/delete", article.ID), session.Authenticated),
		CommentFormURL:   withAuth(fmt.Sprintf("/news/%d/comments/add", article.ID), session.Authenticated),
	}
	page.Success = articleSuccessMessage(r.URL.Query().Get("success"))
	s.renderPage(w, "article", page)
}

func (s *Site) handleNewsPageAlias(w http.ResponseWriter, r *http.Request) {
	if id := r.URL.Query().Get("id"); id != "" {
		target := buildCurrentURL("/news/"+id, cloneQueryWithout(r.URL.Query(), "id"))
		http.Redirect(w, r, target, http.StatusMovedPermanently)
		return
	}
	s.handleNewsList(w, r)
}

func (s *Site) handleRosters(w http.ResponseWriter, r *http.Request) {
	session := sessionFromRequest(r)
	gameItems, err := s.loadGames(r.Context())
	if err != nil {
		s.renderErrorPage(w, r, http.StatusInternalServerError, "Не удалось загрузить дисциплины", err.Error())
		return
	}
	game := normalizedGame(r.URL.Query().Get("game"), false)
	if game == "" {
		game = defaultGame(gameItems)
	}
	if game == "" {
		game = "cs2"
	}

	playerItems, err := s.players.ListByGame(r.Context(), game)
	if err != nil {
		s.renderErrorPage(w, r, http.StatusInternalServerError, "Не удалось загрузить игроков", err.Error())
		return
	}
	matchItems, err := s.matches.ListByGame(r.Context(), game)
	if err != nil {
		s.renderErrorPage(w, r, http.StatusInternalServerError, "Не удалось загрузить матчи", err.Error())
		return
	}
	page := RostersPageData{
		BasePageData: s.basePageData(r, session, "Составы", "rosters"),
		Game:         game,
		Players:      playerItems,
		Past:         pastMatches(matchItems),
		Upcoming:     upcomingMatches(matchItems),
		Games:        gameItems,
		GamesURL:     withAuth("/games", session.Authenticated),
		TeamsURL:     withAuth("/teams", session.Authenticated),
		PlayersURL:   withAuth("/players", session.Authenticated),
		MatchesURL:   withAuth("/matches", session.Authenticated),
	}
	s.renderPage(w, "rosters", page)
}

func (s *Site) handleHistory(w http.ResponseWriter, r *http.Request) {
	session := sessionFromRequest(r)
	items, err := s.history.List(r.Context())
	if err != nil {
		s.renderErrorPage(w, r, http.StatusInternalServerError, "Не удалось загрузить историю", err.Error())
		return
	}
	items = slices.Clone(items)
	slices.SortFunc(items, func(left, right domain.HistoryEvent) int {
		return strings.Compare(left.Date, right.Date)
	})

	page := HistoryPageData{
		BasePageData: s.basePageData(r, session, "История", "history"),
		Items:        items,
		CreateURL:    withAuth("/history/add", session.Authenticated),
	}
	s.renderPage(w, "history", page)
}

func (s *Site) handleContacts(w http.ResponseWriter, r *http.Request) {
	session := sessionFromRequest(r)
	page := ContactsPageData{
		BasePageData: s.basePageData(r, session, "Контакты", "contacts"),
		Topics:       contactTopics(),
		Topic:        "Общие вопросы",
	}
	if r.URL.Query().Get("sent") == "1" {
		page.Success = "Спасибо! Ваше сообщение отправлено."
	}
	s.renderPage(w, "contacts", page)
}

func (s *Site) handleContactSubmit(w http.ResponseWriter, r *http.Request) {
	session := sessionFromRequest(r)
	if err := r.ParseForm(); err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}

	redirectURL := buildCurrentURL("/contacts", url.Values{
		"auth": optionalAuthValue(session),
		"sent": {"1"},
	})
	http.Redirect(w, r, redirectURL, http.StatusSeeOther)
}

func (s *Site) renderPage(w http.ResponseWriter, name string, data any) {
	s.renderPageStatus(w, nil, name, data, http.StatusOK)
}

func (s *Site) renderErrorPage(w http.ResponseWriter, r *http.Request, status int, heading string, message string) {
	page := ErrorPageData{
		BasePageData: s.basePageData(r, sessionFromRequest(r), heading, "error"),
		StatusCode:   status,
		Heading:      heading,
		Message:      message,
	}
	s.renderPageStatus(w, r, "error", page, status)
}

func (s *Site) renderDomainError(w http.ResponseWriter, r *http.Request, err error, heading string) {
	switch {
	case apperrors.IsNotFound(err):
		s.renderErrorPage(w, r, http.StatusNotFound, heading, err.Error())
	case apperrors.IsValidation(err):
		s.renderErrorPage(w, r, http.StatusBadRequest, "Некорректные данные", err.Error())
	default:
		s.renderErrorPage(w, r, http.StatusInternalServerError, "Внутренняя ошибка", err.Error())
	}
}

func (s *Site) basePageData(r *http.Request, session domain.SessionState, title string, page string) BasePageData {
	return BasePageData{
		Title:      fmt.Sprintf("Апельсин eSports — %s", title),
		Page:       page,
		ElapsedTime: formatElapsedDuration(requestElapsed(r)),
		Session:    session,
		LoginURL:   buildAuthURL(r, false),
		LogoutURL:  buildAuthURL(r, true),
		CurrentURL: r.URL.Path,
	}
}

func (s *Site) renderPageStatus(w http.ResponseWriter, r *http.Request, name string, data any, status int) {
	var buffer bytes.Buffer
	if err := s.renderer.Render(&buffer, name, data); err != nil {
		http.Error(w, fmt.Sprintf("template error: %v", err), http.StatusInternalServerError)
		return
	}

	if applyConditionalCaching(w, r, buffer.Bytes(), "private, max-age=0, must-revalidate") {
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	_, _ = w.Write(buffer.Bytes())
}

func articleSuccessMessage(code string) string {
	switch code {
	case "news-created":
		return "Новость опубликована."
	case "news-updated":
		return "Новость обновлена."
	case "comment-created":
		return "Комментарий добавлен."
	case "comment-updated":
		return "Комментарий обновлён."
	case "comment-deleted":
		return "Комментарий удалён."
	default:
		return ""
	}
}
