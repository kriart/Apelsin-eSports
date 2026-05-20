package comments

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

func (r *PostgresRepository) ListByArticle(ctx context.Context, articleID int, options ListOptions) ([]domain.Comment, int, error) {
	base := r.db.NewSelect().Table("comments").Where("news_article_id = ?", articleID)

	total, err := base.Clone().Count(ctx)
	if err != nil {
		return nil, 0, fmt.Errorf("count comments: %w", err)
	}

	var rows []struct {
		ID         int       `bun:"id"`
		ArticleID  int       `bun:"news_article_id"`
		AuthorName string    `bun:"author_name"`
		Body       string    `bun:"body"`
		CreatedAt  time.Time `bun:"created_at"`
		UpdatedAt  time.Time `bun:"updated_at"`
	}

	offset := (options.Page - 1) * options.PerPage
	if err := base.
		Column("id", "news_article_id", "author_name", "body", "created_at", "updated_at").
		OrderExpr("created_at DESC, id DESC").
		Limit(options.PerPage).
		Offset(offset).
		Scan(ctx, &rows); err != nil {
		return nil, 0, fmt.Errorf("list comments: %w", err)
	}

	items := make([]domain.Comment, 0, len(rows))
	for _, row := range rows {
		items = append(items, mapCommentRow(row.ID, row.ArticleID, row.AuthorName, row.Body, row.CreatedAt, row.UpdatedAt))
	}
	return items, total, nil
}

func (r *PostgresRepository) Get(ctx context.Context, articleID int, commentID int) (domain.Comment, error) {
	var row struct {
		ID         int       `bun:"id"`
		ArticleID  int       `bun:"news_article_id"`
		AuthorName string    `bun:"author_name"`
		Body       string    `bun:"body"`
		CreatedAt  time.Time `bun:"created_at"`
		UpdatedAt  time.Time `bun:"updated_at"`
	}

	err := r.db.NewSelect().
		Table("comments").
		Column("id", "news_article_id", "author_name", "body", "created_at", "updated_at").
		Where("id = ?", commentID).
		Where("news_article_id = ?", articleID).
		Limit(1).
		Scan(ctx, &row)
	if err != nil {
		if err == sql.ErrNoRows {
			return domain.Comment{}, &apperrors.NotFoundError{Resource: "comment"}
		}
		return domain.Comment{}, fmt.Errorf("get comment: %w", err)
	}

	return mapCommentRow(row.ID, row.ArticleID, row.AuthorName, row.Body, row.CreatedAt, row.UpdatedAt), nil
}

func (r *PostgresRepository) Create(ctx context.Context, articleID int, input CreateInput) (domain.Comment, error) {
	var id int
	payload := map[string]any{
		"news_article_id": articleID,
		"author_name":     input.AuthorName,
		"body":            input.Body,
	}
	if _, err := r.db.NewInsert().
		Table("comments").
		Model(&payload).
		Returning("id").
		Exec(ctx, &id); err != nil {
		return domain.Comment{}, fmt.Errorf("create comment: %w", err)
	}
	return r.Get(ctx, articleID, id)
}

func (r *PostgresRepository) Update(ctx context.Context, articleID int, commentID int, input UpdateInput) (domain.Comment, error) {
	if _, err := r.Get(ctx, articleID, commentID); err != nil {
		return domain.Comment{}, err
	}

	if _, err := r.db.NewUpdate().
		Table("comments").
		Set("author_name = ?", input.AuthorName).
		Set("body = ?", input.Body).
		Set("updated_at = NOW()").
		Where("id = ?", commentID).
		Where("news_article_id = ?", articleID).
		Exec(ctx); err != nil {
		return domain.Comment{}, fmt.Errorf("update comment: %w", err)
	}
	return r.Get(ctx, articleID, commentID)
}

func (r *PostgresRepository) Delete(ctx context.Context, articleID int, commentID int) error {
	if _, err := r.Get(ctx, articleID, commentID); err != nil {
		return err
	}

	if _, err := r.db.NewDelete().
		Table("comments").
		Where("id = ?", commentID).
		Where("news_article_id = ?", articleID).
		Exec(ctx); err != nil {
		return fmt.Errorf("delete comment: %w", err)
	}
	return nil
}

func mapCommentRow(id int, articleID int, authorName string, body string, createdAt time.Time, updatedAt time.Time) domain.Comment {
	return domain.Comment{
		ID:            id,
		NewsArticleID: articleID,
		AuthorName:    authorName,
		Body:          body,
		CreatedAt:     createdAt.UTC().Format(time.RFC3339),
		UpdatedAt:     updatedAt.UTC().Format(time.RFC3339),
	}
}
