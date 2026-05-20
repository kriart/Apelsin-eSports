package graphql

import (
	"apelsin-esports/internal/auth"
	"apelsin-esports/internal/comments"
	"apelsin-esports/internal/games"
	"apelsin-esports/internal/history"
	"apelsin-esports/internal/matches"
	"apelsin-esports/internal/news"
	"apelsin-esports/internal/players"
	"apelsin-esports/internal/teams"
)

type Resolver struct {
	games    *games.Service
	news     *news.Service
	comments *comments.Service
	teams    *teams.Service
	players  *players.Service
	matches  *matches.Service
	history  *history.Service
	auth     *auth.Manager
}

type Config struct {
	Games    *games.Service
	News     *news.Service
	Comments *comments.Service
	Teams    *teams.Service
	Players  *players.Service
	Matches  *matches.Service
	History  *history.Service
	Auth     *auth.Manager
}

func New(config Config) *Resolver {
	return &Resolver{
		games:    config.Games,
		news:     config.News,
		comments: config.Comments,
		teams:    config.Teams,
		players:  config.Players,
		matches:  config.Matches,
		history:  config.History,
		auth:     config.Auth,
	}
}
