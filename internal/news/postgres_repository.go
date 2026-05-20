package news

import (
	"context"
	"database/sql"
	"fmt"
	"time"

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

func (r *PostgresRepository) List(ctx context.Context, options ListOptions) ([]domain.NewsArticle, int, error) {
	query := r.db.NewSelect().
		TableExpr("news_articles AS na").
		ColumnExpr("na.id").
		ColumnExpr("na.title").
		ColumnExpr("to_char(na.published_at, 'YYYY-MM-DD') AS published_date").
		ColumnExpr("coalesce(g.slug, '') AS game_slug").
		ColumnExpr("na.summary").
		ColumnExpr("na.body").
		ColumnExpr("coalesce(na.image_url, '') AS image_url").
		ColumnExpr("na.featured").
		Join("LEFT JOIN games AS g ON g.id = na.game_id")

	if options.Game != "" && options.Game != "all" {
		query = query.Where("g.slug = ?", options.Game)
	}

	total, err := query.Clone().Count(ctx)
	if err != nil {
		return nil, 0, fmt.Errorf("count news articles: %w", err)
	}

	var rows []struct {
		ID       int    `bun:"id"`
		Title    string `bun:"title"`
		Date     string `bun:"published_date"`
		Game     string `bun:"game_slug"`
		Summary  string `bun:"summary"`
		Body     string `bun:"body"`
		Image    string `bun:"image_url"`
		Featured bool   `bun:"featured"`
	}

	offset := (options.Page - 1) * options.PerPage
	if err := query.
		OrderExpr("na.published_at DESC, na.id DESC").
		Limit(options.PerPage).
		Offset(offset).
		Scan(ctx, &rows); err != nil {
		return nil, 0, fmt.Errorf("list news articles: %w", err)
	}

	items := make([]domain.NewsArticle, 0, len(rows))
	for _, row := range rows {
		items = append(items, domain.NewsArticle{
			ID:       row.ID,
			Title:    row.Title,
			Date:     row.Date,
			Game:     row.Game,
			Content:  row.Summary,
			Body:     row.Body,
			Image:    row.Image,
			Featured: row.Featured,
		})
	}
	return items, total, nil
}

func (r *PostgresRepository) ListFeatured(ctx context.Context, limit int) ([]domain.NewsArticle, error) {
	items, _, err := r.List(ctx, ListOptions{Game: "all", Page: 1, PerPage: 100})
	if err != nil {
		return nil, err
	}

	featured := make([]domain.NewsArticle, 0, limit)
	for _, item := range items {
		if item.Featured {
			featured = append(featured, item)
			if len(featured) == limit {
				break
			}
		}
	}
	return featured, nil
}

func (r *PostgresRepository) Get(ctx context.Context, id int) (domain.NewsArticle, error) {
	var row struct {
		ID       int    `bun:"id"`
		Title    string `bun:"title"`
		Date     string `bun:"published_date"`
		Game     string `bun:"game_slug"`
		Summary  string `bun:"summary"`
		Body     string `bun:"body"`
		Image    string `bun:"image_url"`
		Featured bool   `bun:"featured"`
	}

	err := r.db.NewSelect().
		TableExpr("news_articles AS na").
		ColumnExpr("na.id").
		ColumnExpr("na.title").
		ColumnExpr("to_char(na.published_at, 'YYYY-MM-DD') AS published_date").
		ColumnExpr("coalesce(g.slug, '') AS game_slug").
		ColumnExpr("na.summary").
		ColumnExpr("na.body").
		ColumnExpr("coalesce(na.image_url, '') AS image_url").
		ColumnExpr("na.featured").
		Join("LEFT JOIN games AS g ON g.id = na.game_id").
		Where("(na.id = ? OR na.legacy_id = ?)", id, id).
		OrderExpr("CASE WHEN na.id = ? THEN 0 ELSE 1 END", id).
		Limit(1).
		Scan(ctx, &row)
	if err != nil {
		if err == sql.ErrNoRows {
			return domain.NewsArticle{}, &apperrors.NotFoundError{Resource: "news article"}
		}
		return domain.NewsArticle{}, fmt.Errorf("get news article: %w", err)
	}

	return domain.NewsArticle{
		ID:       row.ID,
		Title:    row.Title,
		Date:     row.Date,
		Game:     row.Game,
		Content:  row.Summary,
		Body:     row.Body,
		Image:    row.Image,
		Featured: row.Featured,
	}, nil
}

func (r *PostgresRepository) Create(ctx context.Context, input CreateInput) (domain.NewsArticle, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return domain.NewsArticle{}, fmt.Errorf("begin news create transaction: %w", err)
	}
	defer func() {
		if err != nil {
			_ = tx.Rollback()
		}
	}()

	var nextID int64
	if err = tx.NewSelect().ColumnExpr("nextval(pg_get_serial_sequence('news_articles', 'id'))").Scan(ctx, &nextID); err != nil {
		return domain.NewsArticle{}, fmt.Errorf("allocate news article id: %w", err)
	}

	gameID, err := r.lookupGameID(ctx, tx, input.Game)
	if err != nil {
		return domain.NewsArticle{}, err
	}

	publishedAt, err := time.Parse("2006-01-02", input.PublishedAt)
	if err != nil {
		return domain.NewsArticle{}, fmt.Errorf("parse published_at: %w", err)
	}

	payload := map[string]any{
		"id":           nextID,
		"legacy_id":    nextID,
		"game_id":      gameID,
		"title":        input.Title,
		"summary":      input.Summary,
		"body":         input.Body,
		"image_url":    nullIfBlank(input.Image),
		"featured":     input.Featured,
		"published_at": publishedAt,
	}

	if _, err = tx.NewInsert().
		Table("news_articles").
		Model(&payload).
		Exec(ctx); err != nil {
		return domain.NewsArticle{}, fmt.Errorf("insert news article: %w", err)
	}
	if err = tx.Commit(); err != nil {
		return domain.NewsArticle{}, fmt.Errorf("commit news create transaction: %w", err)
	}

	return r.Get(ctx, int(nextID))
}

func (r *PostgresRepository) Update(ctx context.Context, id int, input UpdateInput) (domain.NewsArticle, error) {
	article, err := r.Get(ctx, id)
	if err != nil {
		return domain.NewsArticle{}, err
	}

	gameID, err := r.lookupGameID(ctx, r.db, input.Game)
	if err != nil {
		return domain.NewsArticle{}, err
	}

	publishedAt, err := time.Parse("2006-01-02", input.PublishedAt)
	if err != nil {
		return domain.NewsArticle{}, fmt.Errorf("parse published_at: %w", err)
	}

	if _, err := r.db.NewUpdate().
		Table("news_articles").
		Set("game_id = ?", gameID).
		Set("title = ?", input.Title).
		Set("summary = ?", input.Summary).
		Set("body = ?", input.Body).
		Set("image_url = ?", nullIfBlank(input.Image)).
		Set("featured = ?", input.Featured).
		Set("published_at = ?", publishedAt).
		Where("id = ?", article.ID).
		Exec(ctx); err != nil {
		return domain.NewsArticle{}, fmt.Errorf("update news article: %w", err)
	}

	return r.Get(ctx, article.ID)
}

func (r *PostgresRepository) Delete(ctx context.Context, id int) error {
	article, err := r.Get(ctx, id)
	if err != nil {
		return err
	}

	if _, err := r.db.NewDelete().Table("news_articles").Where("id = ?", article.ID).Exec(ctx); err != nil {
		return fmt.Errorf("delete news article: %w", err)
	}
	return nil
}

type queryProvider interface {
	NewSelect() *bun.SelectQuery
}

func (r *PostgresRepository) lookupGameID(ctx context.Context, query queryProvider, slug string) (int64, error) {
	var id int64
	err := query.NewSelect().
		Table("games").
		Column("id").
		Where("slug = ?", slug).
		Limit(1).
		Scan(ctx, &id)
	if err != nil {
		if err == sql.ErrNoRows {
			return 0, &apperrors.ValidationError{
				Message: "Некорректная дисциплина.",
				Fields:  map[string]string{"game": "Выберите дисциплину."},
			}
		}
		return 0, fmt.Errorf("lookup game: %w", err)
	}
	return id, nil
}

func nullIfBlank(value string) any {
	if value == "" {
		return nil
	}
	return value
}
