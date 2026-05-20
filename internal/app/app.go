package app

import (
	"context"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"apelsin-esports/internal/auth"
	"apelsin-esports/internal/comments"
	"apelsin-esports/internal/games"
	graphapi "apelsin-esports/internal/graphql"
	"apelsin-esports/internal/history"
	"apelsin-esports/internal/matches"
	"apelsin-esports/internal/news"
	"apelsin-esports/internal/players"
	"apelsin-esports/internal/storage/jsonstore"
	"apelsin-esports/internal/storage/objectstorage"
	"apelsin-esports/internal/storage/postgresstore"
	"apelsin-esports/internal/teams"
	"apelsin-esports/internal/users"
	"apelsin-esports/internal/web"
)

type App struct {
	site    *web.Site
	closeFn func() error
}

func New() (*App, error) {
	storage, err := objectstorage.NewFromEnv(context.Background())
	if err != nil {
		return nil, err
	}

	data, err := jsonstore.Load(filepath.Join("data", "db.json"))
	if err != nil {
		return nil, err
	}

	newsRepo := news.Repository(news.NewMemoryRepository(data.News))
	commentRepo := comments.Repository(comments.NewMemoryRepository())
	gameRepo := games.Repository(games.NewMemoryRepository(data.Games))
	teamRepo := teams.Repository(teams.NewMemoryRepository(data.Teams))
	playerRepo := players.Repository(players.NewMemoryRepository(data.Players, data.Teams))
	matchRepo := matches.Repository(matches.NewMemoryRepository(data.Matches, data.Teams))
	historyRepo := history.Repository(history.NewMemoryRepository(data.History))
	userRepo := users.Repository(users.NewMemoryRepository())
	closeFn := func() error { return nil }
	if dsn := strings.TrimSpace(os.Getenv("DATABASE_URL")); dsn != "" {
		result, bootstrapErr := postgresstore.Bootstrap(dsn, data)
		if bootstrapErr != nil {
			return nil, bootstrapErr
		}
		data = result.SiteData
		newsRepo = news.NewPostgresRepository(result.DB)
		commentRepo = comments.NewPostgresRepository(result.DB)
		gameRepo = games.NewPostgresRepository(result.DB)
		teamRepo = teams.NewPostgresRepository(result.DB)
		playerRepo = players.NewPostgresRepository(result.DB)
		matchRepo = matches.NewPostgresRepository(result.DB)
		historyRepo = history.NewPostgresRepository(result.DB)
		userRepo = users.NewPostgresRepository(result.DB)
		closeFn = result.SQLDB.Close
	}

	gameService := games.NewService(gameRepo)
	newsService := news.NewService(newsRepo)
	commentService := comments.NewService(commentRepo, newsService, comments.NewBroker())
	teamService := teams.NewService(teamRepo)
	playerService := players.NewService(playerRepo)
	matchService := matches.NewService(matchRepo)
	historyService := history.NewService(historyRepo)
	userService := users.NewService(userRepo, strings.TrimSpace(os.Getenv("AUTH_DEFAULT_ROLE")), strings.TrimSpace(os.Getenv("AUTH_ADMIN_EMAIL")))
	var authManager *auth.Manager
	if strings.TrimSpace(os.Getenv("SUPERTOKENS_CONNECTION_URI")) != "" || strings.TrimSpace(os.Getenv("SUPERTOKENS_API_KEY")) != "" {
		authConfig, configErr := auth.ConfigFromEnv()
		if configErr != nil {
			return nil, configErr
		}
		authManager, err = auth.New(authConfig, userService)
		if err != nil {
			return nil, err
		}
	}
	graphResolver := graphapi.New(graphapi.Config{
		Games:    gameService,
		News:     newsService,
		Comments: commentService,
		Teams:    teamService,
		Players:  playerService,
		Matches:  matchService,
		History:  historyService,
		Auth:     authManager,
	})
	graphHandler, graphPlayground := graphapi.NewHandlers(graphResolver)

	site, err := web.New(web.Config{
		Data:         data,
		TemplateRoot: "templates",
		Games:        gameService,
		News:         newsService,
		Comments:     commentService,
		Teams:        teamService,
		Players:      playerService,
		Matches:      matchService,
		History:      historyService,
		Storage:      storage,
		GraphQL:      graphHandler,
		GraphQLUI:    graphPlayground,
		Auth:         authManager,
	})
	if err != nil {
		_ = closeFn()
		return nil, err
	}

	return &App{
		site:    site,
		closeFn: closeFn,
	}, nil
}

func (a *App) Handler() http.Handler {
	return a.site.Handler()
}

func (a *App) Close() error {
	if a.closeFn == nil {
		return nil
	}
	return a.closeFn()
}
