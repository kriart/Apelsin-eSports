package web

import (
	"context"
	"slices"
	"strings"
	"time"

	"apelsin-esports/internal/domain"
	"apelsin-esports/internal/games"
)

func (s *Site) sortedNews() []domain.NewsArticle {
	items := slices.Clone(s.data.News)
	slices.SortFunc(items, func(left, right domain.NewsArticle) int {
		return strings.Compare(right.Date, left.Date)
	})
	return items
}

func (s *Site) featuredNews() []domain.NewsArticle {
	var items []domain.NewsArticle
	for _, article := range s.sortedNews() {
		if article.Featured {
			items = append(items, article)
		}
	}
	return items
}

func (s *Site) playersByGame(game string) []domain.Player {
	var items []domain.Player
	for _, player := range s.data.Players {
		if player.Game == game {
			items = append(items, player)
		}
	}
	return items
}

func (s *Site) matchesByGame(game string) []domain.Match {
	var items []domain.Match
	for _, match := range s.data.Matches {
		if match.Game == game {
			items = append(items, match)
		}
	}
	return items
}

func (s *Site) newsByID(id int) (domain.NewsArticle, bool) {
	for _, article := range s.data.News {
		if article.ID == id {
			return article, true
		}
	}
	return domain.NewsArticle{}, false
}

func filterNews(news []domain.NewsArticle, game string) []domain.NewsArticle {
	if game == "" || game == "all" {
		return news
	}

	var items []domain.NewsArticle
	for _, article := range news {
		if article.Game == game {
			items = append(items, article)
		}
	}
	return items
}

func normalizedGame(value string, allowAll bool) string {
	return games.NormalizeSlug(value, allowAll)
}

func parseMatchDate(value string) time.Time {
	parsed, err := time.Parse("2006-01-02 15:04", value)
	if err != nil {
		return time.Time{}
	}
	return parsed
}

func pastMatches(matches []domain.Match) []domain.Match {
	items := slices.Clone(matches)
	now := time.Now()
	items = slices.DeleteFunc(items, func(match domain.Match) bool {
		if match.Status != "" {
			return match.Status != "past"
		}
		return parseMatchDate(match.Date).After(now)
	})
	slices.SortFunc(items, func(left, right domain.Match) int {
		return parseMatchDate(right.Date).Compare(parseMatchDate(left.Date))
	})
	return items
}

func upcomingMatches(matches []domain.Match) []domain.Match {
	items := slices.Clone(matches)
	now := time.Now()
	items = slices.DeleteFunc(items, func(match domain.Match) bool {
		if match.Status != "" {
			return match.Status == "past"
		}
		return !parseMatchDate(match.Date).After(now)
	})
	slices.SortFunc(items, func(left, right domain.Match) int {
		return parseMatchDate(left.Date).Compare(parseMatchDate(right.Date))
	})
	return items
}

func (s *Site) loadGames(ctx context.Context) ([]domain.Game, error) {
	if s.games == nil {
		return slices.Clone(s.data.Games), nil
	}
	return s.games.List(ctx)
}

func defaultGame(items []domain.Game) string {
	if len(items) == 0 {
		return ""
	}
	return items[0].Slug
}
