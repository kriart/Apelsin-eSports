package history

import (
	"context"
	"strconv"

	"apelsin-esports/internal/apperrors"
	"apelsin-esports/internal/domain"

	"github.com/uptrace/bun"
)

type PostgresRepository struct {
	db *bun.DB
}

func NewPostgresRepository(db *bun.DB) *PostgresRepository { return &PostgresRepository{db: db} }

func (r *PostgresRepository) List(ctx context.Context, options ListOptions) ([]domain.HistoryEvent, int, error) {
	query := r.db.NewSelect().Model((*historyEventRecord)(nil))
	total, err := query.Count(ctx)
	if err != nil {
		return nil, 0, err
	}
	var rows []historyEventRecord
	if err := query.OrderExpr("event_year ASC, id ASC").
		Limit(options.PerPage).
		Offset((options.Page-1)*options.PerPage).
		Scan(ctx, &rows); err != nil {
		return nil, 0, err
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
	return items, total, nil
}

func (r *PostgresRepository) Get(ctx context.Context, id int) (domain.HistoryEvent, error) {
	var row historyEventRecord
	if err := r.db.NewSelect().Model(&row).Where("id = ?", id).Scan(ctx); err != nil {
		return domain.HistoryEvent{}, &apperrors.NotFoundError{Resource: "history event"}
	}
	return domain.HistoryEvent{ID: int(row.ID), Title: row.Title, Date: strconv.Itoa(row.EventYear), Event: row.Description}, nil
}

func (r *PostgresRepository) Create(ctx context.Context, input CreateInput) (domain.HistoryEvent, error) {
	year, _ := strconv.Atoi(input.EventYear)
	record := &historyEventRecord{Title: input.Title, Description: input.Description, EventYear: year}
	if _, err := r.db.NewInsert().Model(record).Exec(ctx); err != nil {
		return domain.HistoryEvent{}, err
	}
	return r.Get(ctx, int(record.ID))
}

func (r *PostgresRepository) Update(ctx context.Context, id int, input UpdateInput) (domain.HistoryEvent, error) {
	year, _ := strconv.Atoi(input.EventYear)
	result, err := r.db.NewUpdate().
		Table("history_events").
		Set("title = ?", input.Title).
		Set("description = ?", input.Description).
		Set("event_year = ?", year).
		Where("id = ?", id).
		Exec(ctx)
	if err != nil {
		return domain.HistoryEvent{}, err
	}
	affected, _ := result.RowsAffected()
	if affected == 0 {
		return domain.HistoryEvent{}, &apperrors.NotFoundError{Resource: "history event"}
	}
	return r.Get(ctx, id)
}

func (r *PostgresRepository) Delete(ctx context.Context, id int) error {
	result, err := r.db.NewDelete().Table("history_events").Where("id = ?", id).Exec(ctx)
	if err != nil {
		return err
	}
	affected, _ := result.RowsAffected()
	if affected == 0 {
		return &apperrors.NotFoundError{Resource: "history event"}
	}
	return nil
}
