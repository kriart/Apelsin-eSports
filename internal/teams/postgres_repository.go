package teams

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

func NewPostgresRepository(db *bun.DB) *PostgresRepository {
	return &PostgresRepository{db: db}
}

func (r *PostgresRepository) List(ctx context.Context, options ListOptions) ([]domain.Team, int, error) {
	query := r.db.NewSelect().
		TableExpr("teams AS t").
		ColumnExpr("t.id").
		ColumnExpr("t.game_id").
		ColumnExpr("g.slug AS game_slug").
		ColumnExpr("t.name").
		ColumnExpr("coalesce(t.description, '') AS description").
		Join("JOIN games AS g ON g.id = t.game_id")
	if options.Game != "" && options.Game != "all" {
		query = query.Where("g.slug = ?", options.Game)
	}
	total, err := query.Count(ctx)
	if err != nil {
		return nil, 0, err
	}

	var rows []struct {
		ID          int64  `bun:"id"`
		GameID      int64  `bun:"game_id"`
		GameSlug    string `bun:"game_slug"`
		Name        string `bun:"name"`
		Description string `bun:"description"`
	}
	if err := query.OrderExpr("g.slug ASC, t.name ASC").
		Limit(options.PerPage).
		Offset((options.Page-1)*options.PerPage).
		Scan(ctx, &rows); err != nil {
		return nil, 0, err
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
	return items, total, nil
}

func (r *PostgresRepository) Get(ctx context.Context, id int) (domain.Team, error) {
	var row struct {
		ID          int64  `bun:"id"`
		GameID      int64  `bun:"game_id"`
		GameSlug    string `bun:"game_slug"`
		Name        string `bun:"name"`
		Description string `bun:"description"`
	}
	err := r.db.NewSelect().
		TableExpr("teams AS t").
		ColumnExpr("t.id").
		ColumnExpr("t.game_id").
		ColumnExpr("g.slug AS game_slug").
		ColumnExpr("t.name").
		ColumnExpr("coalesce(t.description, '') AS description").
		Join("JOIN games AS g ON g.id = t.game_id").
		Where("t.id = ?", id).
		Scan(ctx, &row)
	if err != nil {
		return domain.Team{}, &apperrors.NotFoundError{Resource: "team"}
	}
	return domain.Team{ID: int(row.ID), GameID: int(row.GameID), Game: row.GameSlug, Name: row.Name, Description: row.Description}, nil
}

func (r *PostgresRepository) Create(ctx context.Context, input CreateInput) (domain.Team, error) {
	gameID, err := r.lookupGameID(ctx, input.Game)
	if err != nil {
		return domain.Team{}, err
	}
	record := map[string]any{
		"game_id":     gameID,
		"name":        input.Name,
		"description": nullIfBlank(input.Description),
	}
	var id int64
	if _, err := r.db.NewInsert().Table("teams").Model(&record).Returning("id").Exec(ctx, &id); err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "unique") {
			return domain.Team{}, &apperrors.ConflictError{Message: "Команда с таким названием уже существует."}
		}
		return domain.Team{}, err
	}
	return r.Get(ctx, int(id))
}

func (r *PostgresRepository) Update(ctx context.Context, id int, input UpdateInput) (domain.Team, error) {
	gameID, err := r.lookupGameID(ctx, input.Game)
	if err != nil {
		return domain.Team{}, err
	}
	result, err := r.db.NewUpdate().
		Table("teams").
		Set("game_id = ?", gameID).
		Set("name = ?", input.Name).
		Set("description = ?", nullIfBlank(input.Description)).
		Where("id = ?", id).
		Exec(ctx)
	if err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "unique") {
			return domain.Team{}, &apperrors.ConflictError{Message: "Команда с таким названием уже существует."}
		}
		return domain.Team{}, err
	}
	affected, _ := result.RowsAffected()
	if affected == 0 {
		return domain.Team{}, &apperrors.NotFoundError{Resource: "team"}
	}
	return r.Get(ctx, id)
}

func (r *PostgresRepository) Delete(ctx context.Context, id int) error {
	result, err := r.db.NewDelete().Table("teams").Where("id = ?", id).Exec(ctx)
	if err != nil {
		return err
	}
	affected, _ := result.RowsAffected()
	if affected == 0 {
		return &apperrors.NotFoundError{Resource: "team"}
	}
	return nil
}

func (r *PostgresRepository) lookupGameID(ctx context.Context, slug string) (int64, error) {
	var row struct {
		ID int64 `bun:"id"`
	}
	if err := r.db.NewSelect().Table("games").Column("id").Where("slug = ?", slug).Scan(ctx, &row); err != nil {
		return 0, &apperrors.ValidationError{Message: "Неизвестная дисциплина.", Fields: map[string]string{"game": "Неизвестная дисциплина."}}
	}
	return row.ID, nil
}

func nullIfBlank(value string) any {
	if strings.TrimSpace(value) == "" {
		return nil
	}
	return value
}
