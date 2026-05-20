package web

import (
	"net/http"

	"apelsin-esports/internal/auth"
	"apelsin-esports/internal/comments"
	"apelsin-esports/internal/domain"
	"apelsin-esports/internal/games"
	"apelsin-esports/internal/history"
	"apelsin-esports/internal/matches"
	"apelsin-esports/internal/news"
	"apelsin-esports/internal/players"
	"apelsin-esports/internal/storage/objectstorage"
	"apelsin-esports/internal/teams"
)

type Site struct {
	renderer  *Renderer
	data      domain.SiteData
	mux       *http.ServeMux
	games     *games.Service
	news      *news.Service
	comments  *comments.Service
	teams     *teams.Service
	players   *players.Service
	matches   *matches.Service
	history   *history.Service
	storage   objectstorage.Storage
	graphQL   http.Handler
	graphQLUI http.Handler
	auth      *auth.Manager
}

type Config struct {
	Data         domain.SiteData
	TemplateRoot string
	Games        *games.Service
	News         *news.Service
	Comments     *comments.Service
	Teams        *teams.Service
	Players      *players.Service
	Matches      *matches.Service
	History      *history.Service
	Storage      objectstorage.Storage
	GraphQL      http.Handler
	GraphQLUI    http.Handler
	Auth         *auth.Manager
}

func New(config Config) (*Site, error) {
	renderer, err := loadRenderer(config.TemplateRoot)
	if err != nil {
		return nil, err
	}

	site := &Site{
		renderer:  renderer,
		data:      config.Data,
		mux:       http.NewServeMux(),
		games:     config.Games,
		news:      config.News,
		comments:  config.Comments,
		teams:     config.Teams,
		players:   config.Players,
		matches:   config.Matches,
		history:   config.History,
		storage:   config.Storage,
		graphQL:   config.GraphQL,
		graphQLUI: config.GraphQLUI,
		auth:      config.Auth,
	}
	site.registerRoutes()
	return site, nil
}

func (s *Site) Handler() http.Handler {
	handler := http.Handler(s.mux)
	if s.auth != nil {
		handler = s.auth.AttachSession(handler)
		handler = s.auth.Middleware(handler)
	}
	handler = withCORS(handler)
	return withTiming(handler)
}
