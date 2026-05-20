package games

import (
	"context"
	"strings"

	"apelsin-esports/internal/apperrors"
	"apelsin-esports/internal/domain"
	"apelsin-esports/internal/storage/postgresstore"

	"github.com/uptrace/bun"
)

type PostgresRepository struct {
	db *bun.DB
}

func NewPostgresRepository(db *bun.DB) *PostgresRepository {
	return &PostgresRepository{db: db}
}

func (r *PostgresRepository) List(ctx context.Context, options ListOptions) ([]domain.Game, int, error) {
	query := r.db.NewSelect().Model((*postgresstore.GameRecord)(nil))
	total, err := query.Count(ctx)
	if err != nil {
		return nil, 0, err
	}

	var rows []postgresstore.GameRecord
	if err := query.OrderExpr("name ASC, id ASC").
		Limit(options.PerPage).
		Offset((options.Page-1)*options.PerPage).
		Scan(ctx, &rows); err != nil {
		return nil, 0, err
	}

	items := make([]domain.Game, 0, len(rows))
	for _, row := range rows {
		items = append(items, domain.Game{
			ID:   int(row.ID),
			Slug: row.Slug,
			Name: row.Name,
		})
	}
	return items, total, nil
}

func (r *PostgresRepository) Get(ctx context.Context, id int) (domain.Game, error) {
	var row postgresstore.GameRecord
	if err := r.db.NewSelect().Model(&row).Where("id = ?", id).Scan(ctx); err != nil {
		return domain.Game{}, &apperrors.NotFoundError{Resource: "game"}
	}
	return domain.Game{ID: int(row.ID), Slug: row.Slug, Name: row.Name}, nil
}

func (r *PostgresRepository) Create(ctx context.Context, input CreateInput) (domain.Game, error) {
	record := postgresstore.GameRecord{
		Slug: input.Slug,
		Name: input.Name,
	}
	if _, err := r.db.NewInsert().Model(&record).Exec(ctx); err != nil {
		if isUniqueConstraint(err) {
			return domain.Game{}, &apperrors.ConflictError{Message: "Дисциплина с таким slug или названием уже существует."}
		}
		return domain.Game{}, err
	}
	return domain.Game{ID: int(record.ID), Slug: record.Slug, Name: record.Name}, nil
}

func (r *PostgresRepository) Update(ctx context.Context, id int, input UpdateInput) (domain.Game, error) {
	result, err := r.db.NewUpdate().
		Model((*postgresstore.GameRecord)(nil)).
		Set("slug = ?", input.Slug).
		Set("name = ?", input.Name).
		Where("id = ?", id).
		Exec(ctx)
	if err != nil {
		if isUniqueConstraint(err) {
			return domain.Game{}, &apperrors.ConflictError{Message: "Дисциплина с таким slug или названием уже существует."}
		}
		return domain.Game{}, err
	}
	affected, _ := result.RowsAffected()
	if affected == 0 {
		return domain.Game{}, &apperrors.NotFoundError{Resource: "game"}
	}
	return r.Get(ctx, id)
}

func (r *PostgresRepository) Delete(ctx context.Context, id int) error {
	result, err := r.db.NewDelete().Model((*postgresstore.GameRecord)(nil)).Where("id = ?", id).Exec(ctx)
	if err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "foreign key") {
			return &apperrors.ConflictError{Message: "Нельзя удалить дисциплину, пока к ней привязаны команды или новости."}
		}
		return err
	}
	affected, _ := result.RowsAffected()
	if affected == 0 {
		return &apperrors.NotFoundError{Resource: "game"}
	}
	return nil
}

func isUniqueConstraint(err error) bool {
	return strings.Contains(strings.ToLower(err.Error()), "unique")
}
