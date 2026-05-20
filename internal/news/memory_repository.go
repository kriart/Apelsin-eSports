package news

import (
	"context"
	"slices"
	"strings"
	"sync"
	"time"

	"apelsin-esports/internal/apperrors"
	"apelsin-esports/internal/domain"
)

type MemoryRepository struct {
	mu     sync.RWMutex
	nextID int
	items  map[int]domain.NewsArticle
	order  []int
}

func NewMemoryRepository(items []domain.NewsArticle) *MemoryRepository {
	repo := &MemoryRepository{
		nextID: 1,
		items:  make(map[int]domain.NewsArticle, len(items)),
	}

	for _, item := range items {
		repo.items[item.ID] = item
		repo.order = append(repo.order, item.ID)
		if item.ID >= repo.nextID {
			repo.nextID = item.ID + 1
		}
	}
	slices.SortFunc(repo.order, func(left, right int) int { return right - left })
	return repo
}

func (r *MemoryRepository) List(_ context.Context, options ListOptions) ([]domain.NewsArticle, int, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	items := r.filtered(options.Game)
	total := len(items)
	start := (options.Page - 1) * options.PerPage
	if start > total {
		return []domain.NewsArticle{}, total, nil
	}
	end := start + options.PerPage
	if end > total {
		end = total
	}

	return slices.Clone(items[start:end]), total, nil
}

func (r *MemoryRepository) ListFeatured(_ context.Context, limit int) ([]domain.NewsArticle, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	var items []domain.NewsArticle
	for _, id := range r.order {
		if r.items[id].Featured {
			items = append(items, r.items[id])
			if len(items) == limit {
				break
			}
		}
	}
	return items, nil
}

func (r *MemoryRepository) Get(_ context.Context, id int) (domain.NewsArticle, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	item, ok := r.items[id]
	if !ok {
		return domain.NewsArticle{}, &apperrors.NotFoundError{Resource: "news article"}
	}
	return item, nil
}

func (r *MemoryRepository) Create(_ context.Context, input CreateInput) (domain.NewsArticle, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	item := domain.NewsArticle{
		ID:       r.nextID,
		Title:    input.Title,
		Date:     input.PublishedAt,
		Game:     input.Game,
		Content:  input.Summary,
		Body:     input.Body,
		Image:    input.Image,
		Featured: input.Featured,
	}
	r.nextID++
	r.items[item.ID] = item
	r.order = append([]int{item.ID}, r.order...)
	return item, nil
}

func (r *MemoryRepository) Update(_ context.Context, id int, input UpdateInput) (domain.NewsArticle, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	item, ok := r.items[id]
	if !ok {
		return domain.NewsArticle{}, &apperrors.NotFoundError{Resource: "news article"}
	}

	item.Title = input.Title
	item.Date = input.PublishedAt
	item.Game = input.Game
	item.Content = input.Summary
	item.Body = input.Body
	item.Image = input.Image
	item.Featured = input.Featured
	r.items[id] = item
	return item, nil
}

func (r *MemoryRepository) Delete(_ context.Context, id int) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, ok := r.items[id]; !ok {
		return &apperrors.NotFoundError{Resource: "news article"}
	}
	delete(r.items, id)
	r.order = slices.DeleteFunc(r.order, func(item int) bool { return item == id })
	return nil
}

func (r *MemoryRepository) filtered(game string) []domain.NewsArticle {
	var items []domain.NewsArticle
	for _, id := range r.order {
		item := r.items[id]
		if game == "" || game == "all" || strings.EqualFold(item.Game, game) {
			items = append(items, item)
		}
	}
	slices.SortFunc(items, func(left, right domain.NewsArticle) int {
		return parseDate(right.Date).Compare(parseDate(left.Date))
	})
	return items
}

func parseDate(value string) time.Time {
	parsed, err := time.Parse("2006-01-02", value)
	if err != nil {
		return time.Time{}
	}
	return parsed
}
