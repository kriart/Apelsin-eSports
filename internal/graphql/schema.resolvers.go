package graphql

import (
	"context"

	"apelsin-esports/internal/comments"
	"apelsin-esports/internal/domain"
	"apelsin-esports/internal/games"
	"apelsin-esports/internal/graphql/generated"
	"apelsin-esports/internal/graphql/model"
	"apelsin-esports/internal/history"
	"apelsin-esports/internal/matches"
	"apelsin-esports/internal/news"
	"apelsin-esports/internal/players"
	"apelsin-esports/internal/teams"
)

func (r *commentResolver) Article(ctx context.Context, obj *model.Comment) (*model.NewsArticle, error) {
	item, err := r.news.Get(ctx, obj.NewsArticleID)
	if err != nil {
		return nil, err
	}
	return mapNewsArticle(item), nil
}

func (r *gameResolver) Teams(ctx context.Context, obj *model.Game, page *int, perPage *int) (*model.TeamPage, error) {
	result, err := r.teams.ListPage(ctx, teams.ListOptions{
		Game:    obj.Slug,
		Page:    intValue(page, 1),
		PerPage: intValue(perPage, 20),
	})
	if err != nil {
		return nil, err
	}
	return mapTeamPage(result.Items, result.Total, result.Page, result.PerPage, result.TotalPages), nil
}

func (r *gameResolver) News(ctx context.Context, obj *model.Game, page *int, perPage *int) (*model.NewsArticlePage, error) {
	result, err := r.news.ListPage(ctx, news.ListOptions{
		Game:    obj.Slug,
		Page:    intValue(page, 1),
		PerPage: intValue(perPage, 10),
	})
	if err != nil {
		return nil, err
	}
	return mapNewsArticlePage(result.Items, result.Total, result.Page, result.PerPage, result.TotalPages), nil
}

func (r *matchResolver) Team(ctx context.Context, obj *model.Match) (*model.Team, error) {
	item, err := r.teams.Get(ctx, obj.TeamID)
	if err != nil {
		return nil, err
	}
	return mapTeam(item), nil
}

func (r *matchResolver) Game(ctx context.Context, obj *model.Match) (*model.Game, error) {
	return r.findGameBySlug(ctx, obj.GameSlug)
}

func (r *mutationResolver) CreateGame(ctx context.Context, input model.GameInput) (*model.Game, error) {
	if _, err := r.requireAdmin(ctx); err != nil {
		return nil, err
	}
	item, err := r.games.Create(ctx, games.CreateInput{
		Name: input.Name,
		Slug: input.Slug,
	})
	if err != nil {
		return nil, err
	}
	return mapGame(item), nil
}

func (r *mutationResolver) UpdateGame(ctx context.Context, id int, input model.GameInput) (*model.Game, error) {
	if _, err := r.requireAdmin(ctx); err != nil {
		return nil, err
	}
	item, err := r.games.Update(ctx, id, games.UpdateInput{
		Name: input.Name,
		Slug: input.Slug,
	})
	if err != nil {
		return nil, err
	}
	return mapGame(item), nil
}

func (r *mutationResolver) DeleteGame(ctx context.Context, id int) (bool, error) {
	if _, err := r.requireAdmin(ctx); err != nil {
		return false, err
	}
	return true, r.games.Delete(ctx, id)
}

func (r *mutationResolver) CreateNews(ctx context.Context, input model.NewsArticleInput) (*model.NewsArticle, error) {
	if _, err := r.requireAdmin(ctx); err != nil {
		return nil, err
	}
	item, err := r.news.Create(ctx, news.CreateInput{
		Title:       input.Title,
		Game:        input.Game,
		Summary:     input.Summary,
		Body:        input.Body,
		Image:       input.Image,
		Featured:    input.Featured,
		PublishedAt: input.PublishedAt,
	})
	if err != nil {
		return nil, err
	}
	return mapNewsArticle(item), nil
}

func (r *mutationResolver) UpdateNews(ctx context.Context, id int, input model.NewsArticleInput) (*model.NewsArticle, error) {
	if _, err := r.requireAdmin(ctx); err != nil {
		return nil, err
	}
	item, err := r.news.Update(ctx, id, news.UpdateInput{
		Title:       input.Title,
		Game:        input.Game,
		Summary:     input.Summary,
		Body:        input.Body,
		Image:       input.Image,
		Featured:    input.Featured,
		PublishedAt: input.PublishedAt,
	})
	if err != nil {
		return nil, err
	}
	return mapNewsArticle(item), nil
}

func (r *mutationResolver) DeleteNews(ctx context.Context, id int) (bool, error) {
	if _, err := r.requireAdmin(ctx); err != nil {
		return false, err
	}
	return true, r.news.Delete(ctx, id)
}

func (r *mutationResolver) CreateComment(ctx context.Context, articleID int, input model.CommentInput) (*model.Comment, error) {
	if _, err := r.requireAuthenticated(ctx); err != nil {
		return nil, err
	}
	item, _, err := r.comments.Create(ctx, articleID, comments.CreateInput{
		AuthorName: input.AuthorName,
		Body:       input.Body,
	})
	if err != nil {
		return nil, err
	}
	return mapComment(item), nil
}

func (r *mutationResolver) UpdateComment(ctx context.Context, articleID int, id int, input model.CommentInput) (*model.Comment, error) {
	if _, err := r.requireAdmin(ctx); err != nil {
		return nil, err
	}
	item, _, err := r.comments.Update(ctx, articleID, id, comments.UpdateInput{
		AuthorName: input.AuthorName,
		Body:       input.Body,
	})
	if err != nil {
		return nil, err
	}
	return mapComment(item), nil
}

func (r *mutationResolver) DeleteComment(ctx context.Context, articleID int, id int) (bool, error) {
	if _, err := r.requireAdmin(ctx); err != nil {
		return false, err
	}
	_, err := r.comments.Delete(ctx, articleID, id)
	return true, err
}

func (r *mutationResolver) CreateTeam(ctx context.Context, input model.TeamInput) (*model.Team, error) {
	if _, err := r.requireAdmin(ctx); err != nil {
		return nil, err
	}
	item, err := r.teams.Create(ctx, teams.CreateInput{
		Game:        input.Game,
		Name:        input.Name,
		Description: input.Description,
	})
	if err != nil {
		return nil, err
	}
	return mapTeam(item), nil
}

func (r *mutationResolver) UpdateTeam(ctx context.Context, id int, input model.TeamInput) (*model.Team, error) {
	if _, err := r.requireAdmin(ctx); err != nil {
		return nil, err
	}
	item, err := r.teams.Update(ctx, id, teams.UpdateInput{
		Game:        input.Game,
		Name:        input.Name,
		Description: input.Description,
	})
	if err != nil {
		return nil, err
	}
	return mapTeam(item), nil
}

func (r *mutationResolver) DeleteTeam(ctx context.Context, id int) (bool, error) {
	if _, err := r.requireAdmin(ctx); err != nil {
		return false, err
	}
	return true, r.teams.Delete(ctx, id)
}

func (r *mutationResolver) CreatePlayer(ctx context.Context, input model.PlayerInput) (*model.Player, error) {
	if _, err := r.requireAdmin(ctx); err != nil {
		return nil, err
	}
	item, err := r.players.Create(ctx, players.CreateInput{
		TeamID:   input.TeamID,
		Name:     input.Name,
		Nickname: input.Nickname,
		Rating:   input.Rating,
		Photo:    input.Photo,
	})
	if err != nil {
		return nil, err
	}
	return mapPlayer(item), nil
}

func (r *mutationResolver) UpdatePlayer(ctx context.Context, id int, input model.PlayerInput) (*model.Player, error) {
	if _, err := r.requireAdmin(ctx); err != nil {
		return nil, err
	}
	item, err := r.players.Update(ctx, id, players.UpdateInput{
		TeamID:   input.TeamID,
		Name:     input.Name,
		Nickname: input.Nickname,
		Rating:   input.Rating,
		Photo:    input.Photo,
	})
	if err != nil {
		return nil, err
	}
	return mapPlayer(item), nil
}

func (r *mutationResolver) DeletePlayer(ctx context.Context, id int) (bool, error) {
	if _, err := r.requireAdmin(ctx); err != nil {
		return false, err
	}
	return true, r.players.Delete(ctx, id)
}

func (r *mutationResolver) CreateMatch(ctx context.Context, input model.MatchInput) (*model.Match, error) {
	if _, err := r.requireAdmin(ctx); err != nil {
		return nil, err
	}
	item, err := r.matches.Create(ctx, matches.CreateInput{
		TeamID:   input.TeamID,
		Opponent: input.Opponent,
		Event:    input.Event,
		Date:     input.Date,
		Status:   input.Status.String(),
		Score:    input.Score,
	})
	if err != nil {
		return nil, err
	}
	return mapMatch(item), nil
}

func (r *mutationResolver) UpdateMatch(ctx context.Context, id int, input model.MatchInput) (*model.Match, error) {
	if _, err := r.requireAdmin(ctx); err != nil {
		return nil, err
	}
	item, err := r.matches.Update(ctx, id, matches.UpdateInput{
		TeamID:   input.TeamID,
		Opponent: input.Opponent,
		Event:    input.Event,
		Date:     input.Date,
		Status:   input.Status.String(),
		Score:    input.Score,
	})
	if err != nil {
		return nil, err
	}
	return mapMatch(item), nil
}

func (r *mutationResolver) DeleteMatch(ctx context.Context, id int) (bool, error) {
	if _, err := r.requireAdmin(ctx); err != nil {
		return false, err
	}
	return true, r.matches.Delete(ctx, id)
}

func (r *mutationResolver) CreateHistoryEvent(ctx context.Context, input model.HistoryEventInput) (*model.HistoryEvent, error) {
	if _, err := r.requireAdmin(ctx); err != nil {
		return nil, err
	}
	item, err := r.history.Create(ctx, history.CreateInput{
		Title:       input.Title,
		Description: input.Description,
		EventYear:   input.EventYear,
	})
	if err != nil {
		return nil, err
	}
	return mapHistoryEvent(item), nil
}

func (r *mutationResolver) UpdateHistoryEvent(ctx context.Context, id int, input model.HistoryEventInput) (*model.HistoryEvent, error) {
	if _, err := r.requireAdmin(ctx); err != nil {
		return nil, err
	}
	item, err := r.history.Update(ctx, id, history.UpdateInput{
		Title:       input.Title,
		Description: input.Description,
		EventYear:   input.EventYear,
	})
	if err != nil {
		return nil, err
	}
	return mapHistoryEvent(item), nil
}

func (r *mutationResolver) DeleteHistoryEvent(ctx context.Context, id int) (bool, error) {
	if _, err := r.requireAdmin(ctx); err != nil {
		return false, err
	}
	return true, r.history.Delete(ctx, id)
}

func (r *newsArticleResolver) Game(ctx context.Context, obj *model.NewsArticle) (*model.Game, error) {
	return r.findGameBySlug(ctx, obj.GameSlug)
}

func (r *newsArticleResolver) Comments(ctx context.Context, obj *model.NewsArticle, page *int, perPage *int) (*model.CommentPage, error) {
	result, _, err := r.comments.ListPageByArticle(ctx, obj.ID, comments.ListOptions{
		Page:    intValue(page, 1),
		PerPage: intValue(perPage, 10),
	})
	if err != nil {
		return nil, err
	}
	return mapCommentPage(result.Items, result.Total, result.Page, result.PerPage, result.TotalPages), nil
}

func (r *playerResolver) Team(ctx context.Context, obj *model.Player) (*model.Team, error) {
	item, err := r.teams.Get(ctx, obj.TeamID)
	if err != nil {
		return nil, err
	}
	return mapTeam(item), nil
}

func (r *playerResolver) Game(ctx context.Context, obj *model.Player) (*model.Game, error) {
	return r.findGameBySlug(ctx, obj.GameSlug)
}

func (r *queryResolver) Games(ctx context.Context, page *int, perPage *int) (*model.GamePage, error) {
	result, err := r.games.ListPage(ctx, games.ListOptions{
		Page:    intValue(page, 1),
		PerPage: intValue(perPage, 20),
	})
	if err != nil {
		return nil, err
	}
	return mapGamePage(result.Items, result.Total, result.Page, result.PerPage, result.TotalPages), nil
}

func (r *queryResolver) Game(ctx context.Context, id int) (*model.Game, error) {
	item, err := r.games.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	return mapGame(item), nil
}

func (r *queryResolver) News(ctx context.Context, game *string, page *int, perPage *int) (*model.NewsArticlePage, error) {
	result, err := r.news.ListPage(ctx, news.ListOptions{
		Game:    stringValue(game, "all"),
		Page:    intValue(page, 1),
		PerPage: intValue(perPage, 10),
	})
	if err != nil {
		return nil, err
	}
	return mapNewsArticlePage(result.Items, result.Total, result.Page, result.PerPage, result.TotalPages), nil
}

func (r *queryResolver) FeaturedNews(ctx context.Context, limit *int) ([]*model.NewsArticle, error) {
	items, err := r.news.ListFeatured(ctx, intValue(limit, 3))
	if err != nil {
		return nil, err
	}
	out := make([]*model.NewsArticle, 0, len(items))
	for _, item := range items {
		out = append(out, mapNewsArticle(item))
	}
	return out, nil
}

func (r *queryResolver) NewsArticle(ctx context.Context, id int) (*model.NewsArticle, error) {
	item, err := r.news.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	return mapNewsArticle(item), nil
}

func (r *queryResolver) Comments(ctx context.Context, articleID int, page *int, perPage *int) (*model.CommentPage, error) {
	result, _, err := r.comments.ListPageByArticle(ctx, articleID, comments.ListOptions{
		Page:    intValue(page, 1),
		PerPage: intValue(perPage, 10),
	})
	if err != nil {
		return nil, err
	}
	return mapCommentPage(result.Items, result.Total, result.Page, result.PerPage, result.TotalPages), nil
}

func (r *queryResolver) Comment(ctx context.Context, articleID int, id int) (*model.Comment, error) {
	item, _, err := r.comments.Get(ctx, articleID, id)
	if err != nil {
		return nil, err
	}
	return mapComment(item), nil
}

func (r *queryResolver) Teams(ctx context.Context, game *string, page *int, perPage *int) (*model.TeamPage, error) {
	result, err := r.teams.ListPage(ctx, teams.ListOptions{
		Game:    stringValue(game, "all"),
		Page:    intValue(page, 1),
		PerPage: intValue(perPage, 20),
	})
	if err != nil {
		return nil, err
	}
	return mapTeamPage(result.Items, result.Total, result.Page, result.PerPage, result.TotalPages), nil
}

func (r *queryResolver) Team(ctx context.Context, id int) (*model.Team, error) {
	item, err := r.teams.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	return mapTeam(item), nil
}

func (r *queryResolver) Players(ctx context.Context, game *string, teamID *int, page *int, perPage *int) (*model.PlayerPage, error) {
	result, err := r.players.ListPage(ctx, players.ListOptions{
		Game:    stringValue(game, "all"),
		TeamID:  intValue(teamID, 0),
		Page:    intValue(page, 1),
		PerPage: intValue(perPage, 20),
	})
	if err != nil {
		return nil, err
	}
	return mapPlayerPage(result.Items, result.Total, result.Page, result.PerPage, result.TotalPages), nil
}

func (r *queryResolver) Player(ctx context.Context, id int) (*model.Player, error) {
	item, err := r.players.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	return mapPlayer(item), nil
}

func (r *queryResolver) Matches(ctx context.Context, game *string, status *model.MatchStatus, page *int, perPage *int) (*model.MatchPage, error) {
	result, err := r.matches.ListPage(ctx, matches.ListOptions{
		Game:    stringValue(game, "all"),
		Status:  matchStatusValue(status),
		Page:    intValue(page, 1),
		PerPage: intValue(perPage, 20),
	})
	if err != nil {
		return nil, err
	}
	return mapMatchPage(result.Items, result.Total, result.Page, result.PerPage, result.TotalPages), nil
}

func (r *queryResolver) Match(ctx context.Context, id int) (*model.Match, error) {
	item, err := r.matches.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	return mapMatch(item), nil
}

func (r *queryResolver) History(ctx context.Context, page *int, perPage *int) (*model.HistoryEventPage, error) {
	result, err := r.history.ListPage(ctx, history.ListOptions{
		Page:    intValue(page, 1),
		PerPage: intValue(perPage, 20),
	})
	if err != nil {
		return nil, err
	}
	return mapHistoryEventPage(result.Items, result.Total, result.Page, result.PerPage, result.TotalPages), nil
}

func (r *queryResolver) HistoryEvent(ctx context.Context, id int) (*model.HistoryEvent, error) {
	item, err := r.history.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	return mapHistoryEvent(item), nil
}

func (r *teamResolver) Game(ctx context.Context, obj *model.Team) (*model.Game, error) {
	return r.findGameBySlug(ctx, obj.GameSlug)
}

func (r *teamResolver) Players(ctx context.Context, obj *model.Team, page *int, perPage *int) (*model.PlayerPage, error) {
	result, err := r.players.ListPage(ctx, players.ListOptions{
		Game:    obj.GameSlug,
		TeamID:  obj.ID,
		Page:    intValue(page, 1),
		PerPage: intValue(perPage, 20),
	})
	if err != nil {
		return nil, err
	}
	return mapPlayerPage(result.Items, result.Total, result.Page, result.PerPage, result.TotalPages), nil
}

func (r *teamResolver) Matches(ctx context.Context, obj *model.Team, status *model.MatchStatus, page *int, perPage *int) (*model.MatchPage, error) {
	items, err := r.matches.ListByGame(ctx, obj.GameSlug)
	if err != nil {
		return nil, err
	}
	if status != nil {
		statusValue := status.String()
		matched := make([]domain.Match, 0, len(items))
		for _, item := range items {
			if item.Status == statusValue {
				matched = append(matched, item)
			}
		}
		items = matched
	}
	filtered, total, resolvedPage, resolvedPerPage, totalPages := paginateMatchesByTeam(items, obj.ID, intValue(page, 1), intValue(perPage, 20))
	return mapMatchPage(filtered, total, resolvedPage, resolvedPerPage, totalPages), nil
}

func (r *Resolver) Comment() generated.CommentResolver { return &commentResolver{r} }
func (r *Resolver) Game() generated.GameResolver       { return &gameResolver{r} }
func (r *Resolver) Match() generated.MatchResolver     { return &matchResolver{r} }
func (r *Resolver) Mutation() generated.MutationResolver {
	return &mutationResolver{r}
}
func (r *Resolver) NewsArticle() generated.NewsArticleResolver { return &newsArticleResolver{r} }
func (r *Resolver) Player() generated.PlayerResolver           { return &playerResolver{r} }
func (r *Resolver) Query() generated.QueryResolver             { return &queryResolver{r} }
func (r *Resolver) Team() generated.TeamResolver               { return &teamResolver{r} }

type commentResolver struct{ *Resolver }
type gameResolver struct{ *Resolver }
type matchResolver struct{ *Resolver }
type mutationResolver struct{ *Resolver }
type newsArticleResolver struct{ *Resolver }
type playerResolver struct{ *Resolver }
type queryResolver struct{ *Resolver }
type teamResolver struct{ *Resolver }
