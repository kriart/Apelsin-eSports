package postgresstore

import (
	"context"
	"fmt"
	"strconv"

	"apelsin-esports/internal/domain"

	"github.com/uptrace/bun"
)

func loadSiteDataFromDatabase(ctx context.Context, db *bun.DB) (domain.SiteData, error) {
	games, err := loadGamesFromDatabase(ctx, db)
	if err != nil {
		return domain.SiteData{}, err
	}
	teams, err := loadTeamsFromDatabase(ctx, db)
	if err != nil {
		return domain.SiteData{}, err
	}
	news, err := loadNewsFromDatabase(ctx, db)
	if err != nil {
		return domain.SiteData{}, err
	}
	players, err := loadPlayersFromDatabase(ctx, db)
	if err != nil {
		return domain.SiteData{}, err
	}
	matches, err := loadMatchesFromDatabase(ctx, db)
	if err != nil {
		return domain.SiteData{}, err
	}
	history, err := loadHistoryFromDatabase(ctx, db)
	if err != nil {
		return domain.SiteData{}, err
	}

	return domain.SiteData{
		Games:   games,
		Teams:   teams,
		News:    news,
		Players: players,
		Matches: matches,
		History: history,
	}, nil
}

func loadGamesFromDatabase(ctx context.Context, db *bun.DB) ([]domain.Game, error) {
	var rows []GameRecord
	if err := db.NewSelect().Model(&rows).OrderExpr("id ASC").Scan(ctx); err != nil {
		return nil, fmt.Errorf("load games from database: %w", err)
	}

	items := make([]domain.Game, 0, len(rows))
	for _, row := range rows {
		items = append(items, domain.Game{
			ID:   int(row.ID),
			Slug: row.Slug,
			Name: row.Name,
		})
	}
	return items, nil
}

func loadTeamsFromDatabase(ctx context.Context, db *bun.DB) ([]domain.Team, error) {
	var rows []struct {
		ID          int64  `bun:"id"`
		GameID      int64  `bun:"game_id"`
		GameSlug    string `bun:"game_slug"`
		Name        string `bun:"name"`
		Description string `bun:"description"`
	}

	err := db.NewSelect().
		TableExpr("teams AS t").
		ColumnExpr("t.id").
		ColumnExpr("t.game_id").
		ColumnExpr("g.slug AS game_slug").
		ColumnExpr("t.name").
		ColumnExpr("coalesce(t.description, '') AS description").
		Join("JOIN games AS g ON g.id = t.game_id").
		OrderExpr("g.slug ASC, t.name ASC").
		Scan(ctx, &rows)
	if err != nil {
		return nil, fmt.Errorf("load teams from database: %w", err)
	}

	items := make([]domain.Team, 0, len(rows))
	for _, row := range rows {
		items = append(items, domain.Team{
			ID:          int(row.ID),
			GameID:      int(row.GameID),
			Game:        row.GameSlug,
			Name:        row.Name,
			Description: row.Description,
		})
	}
	return items, nil
}

func loadNewsFromDatabase(ctx context.Context, db *bun.DB) ([]domain.NewsArticle, error) {
	var rows []struct {
		LegacyID int64  `bun:"legacy_id"`
		Title    string `bun:"title"`
		Date     string `bun:"published_date"`
		Game     string `bun:"game_slug"`
		Content  string `bun:"summary"`
		Body     string `bun:"body"`
		Image    string `bun:"image_url"`
		Featured bool   `bun:"featured"`
	}

	err := db.NewSelect().
		TableExpr("news_articles AS na").
		ColumnExpr("na.legacy_id").
		ColumnExpr("na.title").
		ColumnExpr("to_char(na.published_at, 'YYYY-MM-DD') AS published_date").
		ColumnExpr("coalesce(g.slug, '') AS game_slug").
		ColumnExpr("na.summary").
		ColumnExpr("na.body").
		ColumnExpr("na.image_url").
		ColumnExpr("na.featured").
		Join("LEFT JOIN games AS g ON g.id = na.game_id").
		OrderExpr("na.published_at DESC, na.id DESC").
		Scan(ctx, &rows)
	if err != nil {
		return nil, fmt.Errorf("load news from database: %w", err)
	}

	items := make([]domain.NewsArticle, 0, len(rows))
	for _, row := range rows {
		items = append(items, domain.NewsArticle{
			ID:       int(row.LegacyID),
			Title:    row.Title,
			Date:     row.Date,
			Game:     row.Game,
			Content:  row.Content,
			Body:     row.Body,
			Image:    row.Image,
			Featured: row.Featured,
		})
	}
	return items, nil
}

func loadPlayersFromDatabase(ctx context.Context, db *bun.DB) ([]domain.Player, error) {
	var rows []struct {
		ID       int64  `bun:"id"`
		TeamID   int64  `bun:"team_id"`
		TeamName string `bun:"team_name"`
		Name     string `bun:"full_name"`
		Nickname string `bun:"nickname"`
		Game     string `bun:"game_slug"`
		Rating   string `bun:"rating"`
		Photo    string `bun:"photo_url"`
	}

	err := db.NewSelect().
		TableExpr("players AS p").
		ColumnExpr("p.id").
		ColumnExpr("t.id AS team_id").
		ColumnExpr("t.name AS team_name").
		ColumnExpr("p.full_name").
		ColumnExpr("p.nickname").
		ColumnExpr("g.slug AS game_slug").
		ColumnExpr("coalesce(p.rating, '') AS rating").
		ColumnExpr("coalesce(p.photo_url, '') AS photo_url").
		Join("JOIN team_memberships AS tm ON tm.player_id = p.id").
		Join("JOIN teams AS t ON t.id = tm.team_id").
		Join("JOIN games AS g ON g.id = t.game_id").
		OrderExpr("g.slug ASC, p.nickname ASC").
		Scan(ctx, &rows)
	if err != nil {
		return nil, fmt.Errorf("load players from database: %w", err)
	}

	socialByPlayerID, err := loadPlayerSocialLinks(ctx, db)
	if err != nil {
		return nil, err
	}

	items := make([]domain.Player, 0, len(rows))
	for _, row := range rows {
		items = append(items, domain.Player{
			ID:       int(row.ID),
			TeamID:   int(row.TeamID),
			TeamName: row.TeamName,
			Name:     row.Name,
			Nickname: row.Nickname,
			Game:     row.Game,
			Rating:   row.Rating,
			Photo:    row.Photo,
			Social:   socialByPlayerID[row.ID],
		})
	}
	return items, nil
}

func loadPlayerSocialLinks(ctx context.Context, db *bun.DB) (map[int64]map[string]string, error) {
	var rows []playerSocialLinkRecord
	if err := db.NewSelect().Model(&rows).OrderExpr("player_id ASC, platform ASC").Scan(ctx); err != nil {
		return nil, fmt.Errorf("load player social links: %w", err)
	}

	links := make(map[int64]map[string]string)
	for _, row := range rows {
		if _, ok := links[row.PlayerID]; !ok {
			links[row.PlayerID] = map[string]string{}
		}
		links[row.PlayerID][row.Platform] = row.URL
	}
	return links, nil
}

func loadMatchesFromDatabase(ctx context.Context, db *bun.DB) ([]domain.Match, error) {
	var rows []struct {
		ID       int64  `bun:"id"`
		LegacyID int64  `bun:"legacy_id"`
		TeamID   int64  `bun:"team_id"`
		Game     string `bun:"game_slug"`
		Opponent string `bun:"opponent"`
		Date     string `bun:"match_date_value"`
		Event    string `bun:"event_name"`
		Status   string `bun:"status"`
		Score    string `bun:"score"`
	}

	err := db.NewSelect().
		TableExpr("matches AS m").
		ColumnExpr("m.id").
		ColumnExpr("m.legacy_id").
		ColumnExpr("m.team_id").
		ColumnExpr("g.slug AS game_slug").
		ColumnExpr("m.opponent").
		ColumnExpr("to_char(m.match_date, 'YYYY-MM-DD HH24:MI') AS match_date_value").
		ColumnExpr("m.event_name").
		ColumnExpr("m.status").
		ColumnExpr("coalesce(m.score, '') AS score").
		Join("JOIN teams AS t ON t.id = m.team_id").
		Join("JOIN games AS g ON g.id = t.game_id").
		OrderExpr("m.match_date ASC, m.id ASC").
		Scan(ctx, &rows)
	if err != nil {
		return nil, fmt.Errorf("load matches from database: %w", err)
	}

	teamsByMatchID, err := loadMatchDetails(ctx, db)
	if err != nil {
		return nil, err
	}

	items := make([]domain.Match, 0, len(rows))
	for _, row := range rows {
		items = append(items, domain.Match{
			ID:       int(row.LegacyID),
			TeamID:   int(row.TeamID),
			Game:     row.Game,
			Opponent: row.Opponent,
			Date:     row.Date,
			Event:    row.Event,
			Status:   row.Status,
			Score:    row.Score,
			Teams:    teamsByMatchID[row.ID],
		})
	}
	return items, nil
}

func loadMatchDetails(ctx context.Context, db *bun.DB) (map[int64][]domain.MatchTeam, error) {
	var teamRows []matchTeamRecord
	if err := db.NewSelect().Model(&teamRows).OrderExpr("match_id ASC, sort_order ASC").Scan(ctx); err != nil {
		return nil, fmt.Errorf("load match teams: %w", err)
	}

	var statRows []matchPlayerStatRecord
	if err := db.NewSelect().Model(&statRows).OrderExpr("match_team_id ASC, sort_order ASC").Scan(ctx); err != nil {
		return nil, fmt.Errorf("load match player stats: %w", err)
	}

	playersByTeamID := make(map[int64][]domain.MatchPlayer)
	for _, stat := range statRows {
		playersByTeamID[stat.MatchTeamID] = append(playersByTeamID[stat.MatchTeamID], domain.MatchPlayer{
			Nickname: stat.Nickname,
			Kills:    stat.Kills,
			Deaths:   stat.Deaths,
			Assists:  stat.Assists,
		})
	}

	teamsByMatchID := make(map[int64][]domain.MatchTeam)
	for _, team := range teamRows {
		teamsByMatchID[team.MatchID] = append(teamsByMatchID[team.MatchID], domain.MatchTeam{
			Name:    team.Name,
			Players: playersByTeamID[team.ID],
		})
	}

	return teamsByMatchID, nil
}

func loadHistoryFromDatabase(ctx context.Context, db *bun.DB) ([]domain.HistoryEvent, error) {
	var rows []struct {
		ID          int64  `bun:"id"`
		Title       string `bun:"title"`
		EventYear   int    `bun:"event_year"`
		Description string `bun:"description"`
	}

	err := db.NewSelect().
		TableExpr("history_events AS he").
		ColumnExpr("he.id").
		ColumnExpr("he.title").
		ColumnExpr("he.event_year").
		ColumnExpr("he.description").
		OrderExpr("he.event_year ASC, he.id ASC").
		Scan(ctx, &rows)
	if err != nil {
		return nil, fmt.Errorf("load history from database: %w", err)
	}

	items := make([]domain.HistoryEvent, 0, len(rows))
	for _, row := range rows {
		items = append(items, domain.HistoryEvent{
			ID:    int(row.ID),
			Title: row.Title,
			Date:  strconv.Itoa(row.EventYear),
			Event: row.Description,
		})
	}
	return items, nil
}
