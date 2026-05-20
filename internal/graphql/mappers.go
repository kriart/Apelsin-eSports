package graphql

import (
	"context"
	"fmt"
	"sort"
	"strings"

	"apelsin-esports/internal/domain"
	"apelsin-esports/internal/games"
	"apelsin-esports/internal/graphql/model"
)

func intValue(value *int, fallback int) int {
	if value == nil || *value <= 0 {
		return fallback
	}
	return *value
}

func stringValue(value *string, fallback string) string {
	if value == nil {
		return fallback
	}
	trimmed := strings.TrimSpace(*value)
	if trimmed == "" {
		return fallback
	}
	return trimmed
}

func matchStatusValue(value *model.MatchStatus) string {
	if value == nil {
		return ""
	}
	return strings.TrimSpace(value.String())
}

func toString(value any) string {
	switch typed := value.(type) {
	case nil:
		return ""
	case string:
		return typed
	default:
		return fmt.Sprint(typed)
	}
}

func mapGame(item domain.Game) *model.Game {
	return &model.Game{
		ID:   item.ID,
		Slug: item.Slug,
		Name: item.Name,
	}
}

func mapGamePage(items []domain.Game, total int, page int, perPage int, totalPages int) *model.GamePage {
	out := make([]*model.Game, 0, len(items))
	for _, item := range items {
		out = append(out, mapGame(item))
	}
	return &model.GamePage{
		Items:      out,
		Total:      total,
		Page:       page,
		PerPage:    perPage,
		TotalPages: totalPages,
	}
}

func mapNewsArticle(item domain.NewsArticle) *model.NewsArticle {
	return &model.NewsArticle{
		ID:       item.ID,
		Title:    item.Title,
		Date:     item.Date,
		GameSlug: item.Game,
		Summary:  item.Content,
		Body:     item.Body,
		Image:    item.Image,
		Featured: item.Featured,
	}
}

func mapNewsArticlePage(items []domain.NewsArticle, total int, page int, perPage int, totalPages int) *model.NewsArticlePage {
	out := make([]*model.NewsArticle, 0, len(items))
	for _, item := range items {
		out = append(out, mapNewsArticle(item))
	}
	return &model.NewsArticlePage{
		Items:      out,
		Total:      total,
		Page:       page,
		PerPage:    perPage,
		TotalPages: totalPages,
	}
}

func mapComment(item domain.Comment) *model.Comment {
	return &model.Comment{
		ID:            item.ID,
		NewsArticleID: item.NewsArticleID,
		AuthorName:    item.AuthorName,
		Body:          item.Body,
		CreatedAt:     item.CreatedAt,
		UpdatedAt:     item.UpdatedAt,
	}
}

func mapCommentPage(items []domain.Comment, total int, page int, perPage int, totalPages int) *model.CommentPage {
	out := make([]*model.Comment, 0, len(items))
	for _, item := range items {
		out = append(out, mapComment(item))
	}
	return &model.CommentPage{
		Items:      out,
		Total:      total,
		Page:       page,
		PerPage:    perPage,
		TotalPages: totalPages,
	}
}

func mapTeam(item domain.Team) *model.Team {
	return &model.Team{
		ID:          item.ID,
		GameID:      item.GameID,
		GameSlug:    item.Game,
		Name:        item.Name,
		Description: item.Description,
	}
}

func mapTeamPage(items []domain.Team, total int, page int, perPage int, totalPages int) *model.TeamPage {
	out := make([]*model.Team, 0, len(items))
	for _, item := range items {
		out = append(out, mapTeam(item))
	}
	return &model.TeamPage{
		Items:      out,
		Total:      total,
		Page:       page,
		PerPage:    perPage,
		TotalPages: totalPages,
	}
}

func mapPlayer(item domain.Player) *model.Player {
	return &model.Player{
		ID:          item.ID,
		TeamID:      item.TeamID,
		TeamName:    item.TeamName,
		Name:        item.Name,
		Nickname:    item.Nickname,
		GameSlug:    item.Game,
		Rating:      toString(item.Rating),
		Photo:       item.Photo,
		SocialLinks: mapSocialLinks(item.Social),
	}
}

func mapPlayerPage(items []domain.Player, total int, page int, perPage int, totalPages int) *model.PlayerPage {
	out := make([]*model.Player, 0, len(items))
	for _, item := range items {
		out = append(out, mapPlayer(item))
	}
	return &model.PlayerPage{
		Items:      out,
		Total:      total,
		Page:       page,
		PerPage:    perPage,
		TotalPages: totalPages,
	}
}

func mapMatch(item domain.Match) *model.Match {
	return &model.Match{
		ID:       item.ID,
		TeamID:   item.TeamID,
		GameSlug: item.Game,
		Opponent: item.Opponent,
		Date:     item.Date,
		Event:    item.Event,
		Status:   model.MatchStatus(strings.TrimSpace(item.Status)),
		Score:    item.Score,
		Teams:    mapMatchTeams(item.Teams),
	}
}

func mapMatchPage(items []domain.Match, total int, page int, perPage int, totalPages int) *model.MatchPage {
	out := make([]*model.Match, 0, len(items))
	for _, item := range items {
		out = append(out, mapMatch(item))
	}
	return &model.MatchPage{
		Items:      out,
		Total:      total,
		Page:       page,
		PerPage:    perPage,
		TotalPages: totalPages,
	}
}

func mapMatchTeams(items []domain.MatchTeam) []*model.MatchTeam {
	out := make([]*model.MatchTeam, 0, len(items))
	for _, item := range items {
		out = append(out, &model.MatchTeam{
			Name:    item.Name,
			Players: mapMatchPlayers(item.Players),
		})
	}
	return out
}

func mapMatchPlayers(items []domain.MatchPlayer) []*model.MatchPlayer {
	out := make([]*model.MatchPlayer, 0, len(items))
	for _, item := range items {
		out = append(out, &model.MatchPlayer{
			Nickname: item.Nickname,
			Kills:    toString(item.Kills),
			Deaths:   toString(item.Deaths),
			Assists:  toString(item.Assists),
		})
	}
	return out
}

func mapHistoryEvent(item domain.HistoryEvent) *model.HistoryEvent {
	return &model.HistoryEvent{
		ID:    item.ID,
		Title: item.Title,
		Date:  item.Date,
		Event: item.Event,
	}
}

func mapHistoryEventPage(items []domain.HistoryEvent, total int, page int, perPage int, totalPages int) *model.HistoryEventPage {
	out := make([]*model.HistoryEvent, 0, len(items))
	for _, item := range items {
		out = append(out, mapHistoryEvent(item))
	}
	return &model.HistoryEventPage{
		Items:      out,
		Total:      total,
		Page:       page,
		PerPage:    perPage,
		TotalPages: totalPages,
	}
}

func mapSocialLinks(items map[string]string) []*model.SocialLink {
	if len(items) == 0 {
		return []*model.SocialLink{}
	}
	keys := make([]string, 0, len(items))
	for key := range items {
		keys = append(keys, key)
	}
	sort.Strings(keys)

	out := make([]*model.SocialLink, 0, len(keys))
	for _, key := range keys {
		out = append(out, &model.SocialLink{
			Platform: key,
			URL:      items[key],
		})
	}
	return out
}

func (r *Resolver) findGameBySlug(ctx context.Context, slug string) (*model.Game, error) {
	allGames, err := r.games.List(ctx)
	if err != nil {
		return nil, err
	}
	normalized := games.NormalizeSlug(slug, false)
	for _, item := range allGames {
		if item.Slug == normalized {
			return mapGame(item), nil
		}
	}
	return nil, fmt.Errorf("game with slug %q not found", slug)
}

func paginateMatchesByTeam(items []domain.Match, teamID int, page int, perPage int) ([]domain.Match, int, int, int, int) {
	if page <= 0 {
		page = 1
	}
	if perPage <= 0 {
		perPage = 20
	}

	filtered := make([]domain.Match, 0, len(items))
	for _, item := range items {
		if item.TeamID == teamID {
			filtered = append(filtered, item)
		}
	}

	total := len(filtered)
	totalPages := 1
	if total > 0 {
		totalPages = (total + perPage - 1) / perPage
	}

	start := (page - 1) * perPage
	if start >= total {
		return []domain.Match{}, total, page, perPage, totalPages
	}
	end := start + perPage
	if end > total {
		end = total
	}

	return filtered[start:end], total, page, perPage, totalPages
}
