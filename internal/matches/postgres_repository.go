package matches

import (
	"context"
	"strings"

	"apelsin-esports/internal/apperrors"
	"apelsin-esports/internal/domain"

	"github.com/uptrace/bun"
)

type PostgresRepository struct {
	db *bun.DB
}

func NewPostgresRepository(db *bun.DB) *PostgresRepository { return &PostgresRepository{db: db} }

func (r *PostgresRepository) List(ctx context.Context, options ListOptions) ([]domain.Match, int, error) {
	query := r.baseQuery()
	if options.Game != "" && options.Game != "all" {
		query = query.Where("g.slug = ?", options.Game)
	}
	if strings.TrimSpace(options.Status) != "" {
		query = query.Where("m.status = ?", options.Status)
	}
	total, err := query.Count(ctx)
	if err != nil {
		return nil, 0, err
	}
	var rows []matchRow
	if err := query.OrderExpr("m.match_date ASC, m.id ASC").
		Limit(options.PerPage).
		Offset((options.Page-1)*options.PerPage).
		Scan(ctx, &rows); err != nil {
		return nil, 0, err
	}
	teamsByMatchID, err := r.loadMatchDetails(ctx)
	if err != nil {
		return nil, 0, err
	}
	items := make([]domain.Match, 0, len(rows))
	for _, row := range rows {
		items = append(items, mapMatch(row, teamsByMatchID[row.ID]))
	}
	return items, total, nil
}

func (r *PostgresRepository) Get(ctx context.Context, id int) (domain.Match, error) {
	var row matchRow
	if err := r.baseQuery().Where("(m.id = ? OR m.legacy_id = ?)", id, id).OrderExpr("CASE WHEN m.id = ? THEN 0 ELSE 1 END", id).Limit(1).Scan(ctx, &row); err != nil {
		return domain.Match{}, &apperrors.NotFoundError{Resource: "match"}
	}
	teamsByMatchID, err := r.loadMatchDetails(ctx)
	if err != nil {
		return domain.Match{}, err
	}
	return mapMatch(row, teamsByMatchID[row.ID]), nil
}

func (r *PostgresRepository) Create(ctx context.Context, input CreateInput) (domain.Match, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return domain.Match{}, err
	}
	defer func() { _ = tx.Rollback() }()

	var nextID int64
	if err := tx.NewRaw("SELECT nextval(pg_get_serial_sequence('matches', 'id'))").Scan(ctx, &nextID); err != nil {
		return domain.Match{}, err
	}
	payload := map[string]any{
		"id":         nextID,
		"legacy_id":  nextID,
		"team_id":    input.TeamID,
		"opponent":   input.Opponent,
		"event_name": input.Event,
		"match_date": input.Date,
		"status":     input.Status,
		"score":      nullIfBlank(input.Score),
	}
	if _, err := tx.NewInsert().Table("matches").Model(&payload).Exec(ctx); err != nil {
		return domain.Match{}, err
	}
	if err := tx.Commit(); err != nil {
		return domain.Match{}, err
	}
	return r.Get(ctx, int(nextID))
}

func (r *PostgresRepository) Update(ctx context.Context, id int, input UpdateInput) (domain.Match, error) {
	result, err := r.db.NewUpdate().
		Table("matches").
		Set("team_id = ?", input.TeamID).
		Set("opponent = ?", input.Opponent).
		Set("event_name = ?", input.Event).
		Set("match_date = ?", input.Date).
		Set("status = ?", input.Status).
		Set("score = ?", nullIfBlank(input.Score)).
		Where("(id = ? OR legacy_id = ?)", id, id).
		Exec(ctx)
	if err != nil {
		return domain.Match{}, err
	}
	affected, _ := result.RowsAffected()
	if affected == 0 {
		return domain.Match{}, &apperrors.NotFoundError{Resource: "match"}
	}
	return r.Get(ctx, id)
}

func (r *PostgresRepository) Delete(ctx context.Context, id int) error {
	result, err := r.db.NewDelete().Table("matches").Where("(id = ? OR legacy_id = ?)", id, id).Exec(ctx)
	if err != nil {
		return err
	}
	affected, _ := result.RowsAffected()
	if affected == 0 {
		return &apperrors.NotFoundError{Resource: "match"}
	}
	return nil
}

type matchRow struct {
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

func (r *PostgresRepository) baseQuery() *bun.SelectQuery {
	return r.db.NewSelect().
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
		Join("JOIN games AS g ON g.id = t.game_id")
}

func (r *PostgresRepository) loadMatchDetails(ctx context.Context) (map[int64][]domain.MatchTeam, error) {
	var teamRows []struct {
		ID        int64  `bun:"id"`
		MatchID   int64  `bun:"match_id"`
		Name      string `bun:"name"`
		SortOrder int    `bun:"sort_order"`
	}
	if err := r.db.NewSelect().Table("match_teams").Column("id", "match_id", "name", "sort_order").OrderExpr("match_id ASC, sort_order ASC").Scan(ctx, &teamRows); err != nil {
		return nil, err
	}
	var statRows []struct {
		MatchTeamID int64  `bun:"match_team_id"`
		Nickname    string `bun:"nickname"`
		Kills       string `bun:"kills"`
		Deaths      string `bun:"deaths"`
		Assists     string `bun:"assists"`
		SortOrder   int    `bun:"sort_order"`
	}
	if err := r.db.NewSelect().Table("match_player_stats").Column("match_team_id", "nickname", "kills", "deaths", "assists", "sort_order").OrderExpr("match_team_id ASC, sort_order ASC").Scan(ctx, &statRows); err != nil {
		return nil, err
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

func mapMatch(row matchRow, teams []domain.MatchTeam) domain.Match {
	return domain.Match{
		ID:       int(row.ID),
		TeamID:   int(row.TeamID),
		Game:     row.Game,
		Opponent: row.Opponent,
		Date:     row.Date,
		Event:    row.Event,
		Status:   row.Status,
		Score:    row.Score,
		Teams:    teams,
	}
}

func nullIfBlank(value string) any {
	if strings.TrimSpace(value) == "" {
		return nil
	}
	return value
}
