package players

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

func (r *PostgresRepository) List(ctx context.Context, options ListOptions) ([]domain.Player, int, error) {
	query := r.baseQuery()
	if options.TeamID > 0 {
		query = query.Where("t.id = ?", options.TeamID)
	}
	if options.Game != "" && options.Game != "all" {
		query = query.Where("g.slug = ?", options.Game)
	}
	total, err := query.Count(ctx)
	if err != nil {
		return nil, 0, err
	}
	var rows []playerRow
	if err := query.OrderExpr("g.slug ASC, p.nickname ASC").
		Limit(options.PerPage).
		Offset((options.Page-1)*options.PerPage).
		Scan(ctx, &rows); err != nil {
		return nil, 0, err
	}
	socialByPlayerID, err := r.loadSocial(ctx)
	if err != nil {
		return nil, 0, err
	}
	items := make([]domain.Player, 0, len(rows))
	for _, row := range rows {
		items = append(items, mapPlayer(row, socialByPlayerID[row.ID]))
	}
	return items, total, nil
}

func (r *PostgresRepository) Get(ctx context.Context, id int) (domain.Player, error) {
	var row playerRow
	if err := r.baseQuery().Where("p.id = ?", id).Scan(ctx, &row); err != nil {
		return domain.Player{}, &apperrors.NotFoundError{Resource: "player"}
	}
	socialByPlayerID, err := r.loadSocial(ctx)
	if err != nil {
		return domain.Player{}, err
	}
	return mapPlayer(row, socialByPlayerID[row.ID]), nil
}

func (r *PostgresRepository) Create(ctx context.Context, input CreateInput) (domain.Player, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return domain.Player{}, err
	}
	defer func() { _ = tx.Rollback() }()

	payload := map[string]any{
		"full_name": input.Name,
		"nickname":  input.Nickname,
		"rating":    nullIfBlank(input.Rating),
		"photo_url": nullIfBlank(input.Photo),
	}
	var id int64
	if _, err := tx.NewInsert().Table("players").Model(&payload).Returning("id").Exec(ctx, &id); err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "unique") {
			return domain.Player{}, &apperrors.ConflictError{Message: "Игрок с таким никнеймом уже существует."}
		}
		return domain.Player{}, err
	}
	if _, err := tx.NewInsert().Table("team_memberships").Model(&map[string]any{
		"team_id":   input.TeamID,
		"player_id": id,
	}).Exec(ctx); err != nil {
		return domain.Player{}, err
	}
	if err := tx.Commit(); err != nil {
		return domain.Player{}, err
	}
	return r.Get(ctx, int(id))
}

func (r *PostgresRepository) Update(ctx context.Context, id int, input UpdateInput) (domain.Player, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return domain.Player{}, err
	}
	defer func() { _ = tx.Rollback() }()

	result, err := tx.NewUpdate().
		Table("players").
		Set("full_name = ?", input.Name).
		Set("nickname = ?", input.Nickname).
		Set("rating = ?", nullIfBlank(input.Rating)).
		Set("photo_url = ?", nullIfBlank(input.Photo)).
		Where("id = ?", id).
		Exec(ctx)
	if err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "unique") {
			return domain.Player{}, &apperrors.ConflictError{Message: "Игрок с таким никнеймом уже существует."}
		}
		return domain.Player{}, err
	}
	affected, _ := result.RowsAffected()
	if affected == 0 {
		return domain.Player{}, &apperrors.NotFoundError{Resource: "player"}
	}
	if _, err := tx.NewDelete().Table("team_memberships").Where("player_id = ?", id).Exec(ctx); err != nil {
		return domain.Player{}, err
	}
	if _, err := tx.NewInsert().Table("team_memberships").Model(&map[string]any{
		"team_id":   input.TeamID,
		"player_id": id,
	}).Exec(ctx); err != nil {
		return domain.Player{}, err
	}
	if err := tx.Commit(); err != nil {
		return domain.Player{}, err
	}
	return r.Get(ctx, id)
}

func (r *PostgresRepository) Delete(ctx context.Context, id int) error {
	result, err := r.db.NewDelete().Table("players").Where("id = ?", id).Exec(ctx)
	if err != nil {
		return err
	}
	affected, _ := result.RowsAffected()
	if affected == 0 {
		return &apperrors.NotFoundError{Resource: "player"}
	}
	return nil
}

type playerRow struct {
	ID       int64  `bun:"id"`
	TeamID   int64  `bun:"team_id"`
	TeamName string `bun:"team_name"`
	Name     string `bun:"full_name"`
	Nickname string `bun:"nickname"`
	Game     string `bun:"game_slug"`
	Rating   string `bun:"rating"`
	Photo    string `bun:"photo_url"`
}

func (r *PostgresRepository) baseQuery() *bun.SelectQuery {
	return r.db.NewSelect().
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
		Join("JOIN games AS g ON g.id = t.game_id")
}

func (r *PostgresRepository) loadSocial(ctx context.Context) (map[int64]map[string]string, error) {
	var rows []struct {
		PlayerID int64  `bun:"player_id"`
		Platform string `bun:"platform"`
		URL      string `bun:"url"`
	}
	if err := r.db.NewSelect().Table("player_social_links").Column("player_id", "platform", "url").Scan(ctx, &rows); err != nil {
		return nil, err
	}
	result := make(map[int64]map[string]string)
	for _, row := range rows {
		if result[row.PlayerID] == nil {
			result[row.PlayerID] = map[string]string{}
		}
		result[row.PlayerID][row.Platform] = row.URL
	}
	return result, nil
}

func mapPlayer(row playerRow, social map[string]string) domain.Player {
	if social == nil {
		social = map[string]string{}
	}
	return domain.Player{
		ID:       int(row.ID),
		TeamID:   int(row.TeamID),
		TeamName: row.TeamName,
		Name:     row.Name,
		Nickname: row.Nickname,
		Game:     row.Game,
		Rating:   row.Rating,
		Photo:    row.Photo,
		Social:   social,
	}
}

func nullIfBlank(value string) any {
	if strings.TrimSpace(value) == "" {
		return nil
	}
	return value
}
