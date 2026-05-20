package comments

import (
	"context"
	"slices"
	"sync"
	"time"

	"apelsin-esports/internal/apperrors"
	"apelsin-esports/internal/domain"
)

type MemoryRepository struct {
	mu      sync.RWMutex
	nextID  int
	byID    map[int]domain.Comment
	article map[int][]int
}

func NewMemoryRepository() *MemoryRepository {
	return &MemoryRepository{
		nextID:  1,
		byID:    make(map[int]domain.Comment),
		article: make(map[int][]int),
	}
}

func (r *MemoryRepository) ListByArticle(_ context.Context, articleID int, options ListOptions) ([]domain.Comment, int, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	ids := slices.Clone(r.article[articleID])
	total := len(ids)
	start := (options.Page - 1) * options.PerPage
	if start > total {
		return []domain.Comment{}, total, nil
	}
	end := start + options.PerPage
	if end > total {
		end = total
	}

	items := make([]domain.Comment, 0, end-start)
	for _, id := range ids[start:end] {
		items = append(items, r.byID[id])
	}
	return items, total, nil
}

func (r *MemoryRepository) Get(_ context.Context, articleID int, commentID int) (domain.Comment, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	comment, ok := r.byID[commentID]
	if !ok || comment.NewsArticleID != articleID {
		return domain.Comment{}, &apperrors.NotFoundError{Resource: "comment"}
	}
	return comment, nil
}

func (r *MemoryRepository) Create(_ context.Context, articleID int, input CreateInput) (domain.Comment, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	now := time.Now().UTC().Format(time.RFC3339)
	comment := domain.Comment{
		ID:            r.nextID,
		NewsArticleID: articleID,
		AuthorName:    input.AuthorName,
		Body:          input.Body,
		CreatedAt:     now,
		UpdatedAt:     now,
	}
	r.nextID++
	r.byID[comment.ID] = comment
	r.article[articleID] = append([]int{comment.ID}, r.article[articleID]...)
	return comment, nil
}

func (r *MemoryRepository) Update(_ context.Context, articleID int, commentID int, input UpdateInput) (domain.Comment, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	comment, ok := r.byID[commentID]
	if !ok || comment.NewsArticleID != articleID {
		return domain.Comment{}, &apperrors.NotFoundError{Resource: "comment"}
	}

	comment.AuthorName = input.AuthorName
	comment.Body = input.Body
	comment.UpdatedAt = time.Now().UTC().Format(time.RFC3339)
	r.byID[commentID] = comment
	return comment, nil
}

func (r *MemoryRepository) Delete(_ context.Context, articleID int, commentID int) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	comment, ok := r.byID[commentID]
	if !ok || comment.NewsArticleID != articleID {
		return &apperrors.NotFoundError{Resource: "comment"}
	}

	delete(r.byID, commentID)
	r.article[articleID] = slices.DeleteFunc(r.article[articleID], func(id int) bool { return id == commentID })
	return nil
}
