package postgresstore

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"

	"apelsin-esports/internal/domain"

	"github.com/uptrace/bun"
)

func seedDatabaseIfNeeded(ctx context.Context, db *bun.DB, data domain.SiteData) error {
	count, err := db.NewSelect().Model((*newsArticleRecord)(nil)).Count(ctx)
	if err != nil {
		return fmt.Errorf("count news_articles: %w", err)
	}
	if count > 0 {
		if err := seedPlayerSocialLinks(ctx, db, data); err != nil {
			return err
		}
		return seedMatchDetails(ctx, db, data)
	}

	return db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		games := make([]GameRecord, 0, len(data.Games))
		for _, game := range data.Games {
			games = append(games, GameRecord{
				Slug: strings.TrimSpace(game.Slug),
				Name: strings.TrimSpace(game.Name),
			})
		}
		if len(games) == 0 {
			games = []GameRecord{
				{Slug: "cs2", Name: "CS2"},
				{Slug: "dota2", Name: "Dota 2"},
				{Slug: "rl", Name: "Rocket League"},
			}
		}
		if _, err := tx.NewInsert().Model(&games).Exec(ctx); err != nil {
			return fmt.Errorf("insert games: %w", err)
		}

		gameIDs := make(map[string]int64, len(games))
		for _, game := range games {
			gameIDs[game.Slug] = game.ID
		}

		teams := []teamRecord{
			{GameID: gameIDs["cs2"], Name: "Апельсин eSports CS2", Description: "Основной состав по Counter-Strike 2."},
			{GameID: gameIDs["dota2"], Name: "Апельсин eSports Dota 2", Description: "Основной состав по Dota 2."},
			{GameID: gameIDs["rl"], Name: "Апельсин eSports Rocket League", Description: "Основной состав по Rocket League."},
		}
		if _, err := tx.NewInsert().Model(&teams).Exec(ctx); err != nil {
			return fmt.Errorf("insert teams: %w", err)
		}

		teamIDs := map[string]int64{
			"cs2":   teams[0].ID,
			"dota2": teams[1].ID,
			"rl":    teams[2].ID,
		}

		players := make([]playerRecord, 0, len(data.Players))
		playerGame := make(map[string]string, len(data.Players))
		for _, player := range data.Players {
			players = append(players, playerRecord{
				FullName: player.Name,
				Nickname: player.Nickname,
				Rating:   formatValue(player.Rating),
				PhotoURL: player.Photo,
			})
			playerGame[player.Nickname] = player.Game
		}
		if len(players) > 0 {
			if _, err := tx.NewInsert().Model(&players).Exec(ctx); err != nil {
				return fmt.Errorf("insert players: %w", err)
			}
		}

		if err := insertPlayerSocialLinks(ctx, tx, players, data); err != nil {
			return err
		}

		memberships := make([]teamMembershipRecord, 0, len(players))
		for _, player := range players {
			teamID, ok := teamIDs[playerGame[player.Nickname]]
			if !ok {
				continue
			}
			memberships = append(memberships, teamMembershipRecord{
				TeamID:   teamID,
				PlayerID: player.ID,
			})
		}
		if len(memberships) > 0 {
			if _, err := tx.NewInsert().Model(&memberships).Exec(ctx); err != nil {
				return fmt.Errorf("insert memberships: %w", err)
			}
		}

		matches := make([]matchRecord, 0, len(data.Matches))
		for _, match := range data.Matches {
			matchDate := parseMatchDate(match.Date)
			if matchDate.IsZero() {
				continue
			}
			matches = append(matches, matchRecord{
				LegacyID:  int64(match.ID),
				TeamID:    teamIDs[match.Game],
				Opponent:  match.Opponent,
				EventName: match.Event,
				MatchDate: matchDate,
				Status:    match.Status,
				Score:     match.Score,
			})
		}
		if len(matches) > 0 {
			if _, err := tx.NewInsert().Model(&matches).Exec(ctx); err != nil {
				return fmt.Errorf("insert matches: %w", err)
			}
		}

		if err := insertMatchDetails(ctx, tx, matches, players, data); err != nil {
			return err
		}

		articles := make([]newsArticleRecord, 0, len(data.News))
		for _, article := range data.News {
			publishedAt, err := time.Parse("2006-01-02", article.Date)
			if err != nil {
				return fmt.Errorf("parse news date %d: %w", article.ID, err)
			}

			var gameID *int64
			if id, ok := gameIDs[article.Game]; ok {
				gameID = &id
			}

			articles = append(articles, newsArticleRecord{
				LegacyID:    int64(article.ID),
				GameID:      gameID,
				Title:       article.Title,
				Summary:     article.Content,
				Body:        article.Body,
				ImageURL:    article.Image,
				Featured:    article.Featured,
				PublishedAt: publishedAt,
			})
		}
		if len(articles) > 0 {
			if _, err := tx.NewInsert().Model(&articles).Exec(ctx); err != nil {
				return fmt.Errorf("insert news: %w", err)
			}
		}

		history := make([]historyEventRecord, 0, len(data.History))
		for _, event := range data.History {
			year, err := strconv.Atoi(strings.TrimSpace(event.Date))
			if err != nil {
				return fmt.Errorf("parse history year %q: %w", event.Date, err)
			}
			history = append(history, historyEventRecord{
				Title:       event.Event,
				Description: event.Event,
				EventYear:   year,
			})
		}
		if len(history) > 0 {
			if _, err := tx.NewInsert().Model(&history).Exec(ctx); err != nil {
				return fmt.Errorf("insert history: %w", err)
			}
		}

		return nil
	})
}

func seedPlayerSocialLinks(ctx context.Context, db bun.IDB, data domain.SiteData) error {
	var players []playerRecord
	if err := db.NewSelect().Model(&players).Scan(ctx); err != nil {
		return fmt.Errorf("load players for social links: %w", err)
	}
	return insertPlayerSocialLinks(ctx, db, players, data)
}

func seedMatchDetails(ctx context.Context, db bun.IDB, data domain.SiteData) error {
	var matches []matchRecord
	if err := db.NewSelect().Model(&matches).Scan(ctx); err != nil {
		return fmt.Errorf("load matches for details: %w", err)
	}

	var players []playerRecord
	if err := db.NewSelect().Model(&players).Scan(ctx); err != nil {
		return fmt.Errorf("load players for match details: %w", err)
	}

	return insertMatchDetails(ctx, db, matches, players, data)
}

func insertPlayerSocialLinks(ctx context.Context, db bun.IDB, players []playerRecord, data domain.SiteData) error {
	playerIDs := make(map[string]int64, len(players))
	for _, player := range players {
		playerIDs[player.Nickname] = player.ID
	}

	links := make([]playerSocialLinkRecord, 0)
	for _, player := range data.Players {
		playerID, ok := playerIDs[player.Nickname]
		if !ok {
			continue
		}
		for platform, url := range player.Social {
			if strings.TrimSpace(url) == "" {
				continue
			}
			links = append(links, playerSocialLinkRecord{
				PlayerID: playerID,
				Platform: platform,
				URL:      url,
			})
		}
	}

	if len(links) == 0 {
		return nil
	}

	if _, err := db.NewInsert().Model(&links).On("CONFLICT (player_id, platform) DO NOTHING").Exec(ctx); err != nil {
		return fmt.Errorf("insert player social links: %w", err)
	}
	return nil
}

func insertMatchDetails(ctx context.Context, db bun.IDB, matches []matchRecord, players []playerRecord, data domain.SiteData) error {
	matchIDs := make(map[int]int64, len(matches))
	for _, match := range matches {
		matchIDs[int(match.LegacyID)] = match.ID
	}

	playerIDs := make(map[string]int64, len(players))
	for _, player := range players {
		playerIDs[player.Nickname] = player.ID
	}

	matchTeams := make([]matchTeamRecord, 0)
	for _, match := range data.Matches {
		matchID, ok := matchIDs[match.ID]
		if !ok || len(match.Teams) == 0 {
			continue
		}
		for teamIndex, team := range match.Teams {
			matchTeams = append(matchTeams, matchTeamRecord{
				MatchID:   matchID,
				Name:      team.Name,
				SortOrder: teamIndex,
			})
		}
	}

	if len(matchTeams) == 0 {
		return nil
	}

	if _, err := db.NewInsert().Model(&matchTeams).On("CONFLICT (match_id, sort_order) DO NOTHING").Exec(ctx); err != nil {
		return fmt.Errorf("insert match teams: %w", err)
	}

	var persistedTeams []matchTeamRecord
	if err := db.NewSelect().Model(&persistedTeams).OrderExpr("match_id ASC, sort_order ASC").Scan(ctx); err != nil {
		return fmt.Errorf("load persisted match teams: %w", err)
	}

	teamIDs := make(map[string]int64, len(persistedTeams))
	for _, team := range persistedTeams {
		key := fmt.Sprintf("%d:%d", team.MatchID, team.SortOrder)
		teamIDs[key] = team.ID
	}

	stats := make([]matchPlayerStatRecord, 0)
	for _, match := range data.Matches {
		matchID, ok := matchIDs[match.ID]
		if !ok || len(match.Teams) == 0 {
			continue
		}
		for teamIndex, team := range match.Teams {
			teamID, ok := teamIDs[fmt.Sprintf("%d:%d", matchID, teamIndex)]
			if !ok {
				continue
			}
			for playerIndex, player := range team.Players {
				var playerID *int64
				if id, ok := playerIDs[player.Nickname]; ok {
					playerID = &id
				}
				stats = append(stats, matchPlayerStatRecord{
					MatchTeamID: teamID,
					PlayerID:    playerID,
					Nickname:    player.Nickname,
					Kills:       formatValue(player.Kills),
					Deaths:      formatValue(player.Deaths),
					Assists:     formatValue(player.Assists),
					SortOrder:   playerIndex,
				})
			}
		}
	}

	if len(stats) == 0 {
		return nil
	}

	if _, err := db.NewInsert().Model(&stats).On("CONFLICT (match_team_id, sort_order) DO NOTHING").Exec(ctx); err != nil {
		return fmt.Errorf("insert match player stats: %w", err)
	}
	return nil
}

func parseMatchDate(value string) time.Time {
	parsed, err := time.Parse("2006-01-02 15:04", value)
	if err != nil {
		return time.Time{}
	}
	return parsed
}

func formatValue(value any) string {
	switch typed := value.(type) {
	case nil:
		return "-"
	case json.Number:
		return typed.String()
	case float64:
		return strconv.FormatFloat(typed, 'f', -1, 64)
	case string:
		if strings.TrimSpace(typed) == "" {
			return "-"
		}
		return typed
	default:
		return fmt.Sprint(typed)
	}
}
