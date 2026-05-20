package history

import (
	"context"
	"slices"

	"apelsin-esports/internal/apperrors"
	"apelsin-esports/internal/domain"
)

type MemoryRepository struct {
	items  map[int]domain.HistoryEvent
	order  []int
	nextID int
}

func NewMemoryRepository(items []domain.HistoryEvent) *MemoryRepository {
	repo := &MemoryRepository{
		items:  make(map[int]domain.HistoryEvent, len(items)),
		order:  make([]int, 0, len(items)),
		nextID: 1,
	}
	for _, item := range items {
		if item.ID >= repo.nextID {
			repo.nextID = item.ID + 1
		}
		repo.items[item.ID] = item
		repo.order = append(repo.order, item.ID)
	}
	return repo
}

func (r *MemoryRepository) List(_ context.Context, options ListOptions) ([]domain.HistoryEvent, int, error) {
	items := make([]domain.HistoryEvent, 0, len(r.order))
	for _, id := range r.order {
		items = append(items, r.items[id])
	}
	slices.SortFunc(items, func(left, right domain.HistoryEvent) int {
		return left.ID - right.ID
	})
	total := len(items)
	start := (options.Page - 1) * options.PerPage
	if start > total {
		return []domain.HistoryEvent{}, total, nil
	}
	end := min(start+options.PerPage, total)
	return items[start:end], total, nil
}

func (r *MemoryRepository) Get(_ context.Context, id int) (domain.HistoryEvent, error) {
	item, ok := r.items[id]
	if !ok {
		return domain.HistoryEvent{}, &apperrors.NotFoundError{Resource: "history event"}
	}
	return item, nil
}

func (r *MemoryRepository) Create(_ context.Context, input CreateInput) (domain.HistoryEvent, error) {
	item := domain.HistoryEvent{
		ID:    r.nextID,
		Title: input.Title,
		Date:  input.EventYear,
		Event: input.Description,
	}
	r.nextID++
	r.items[item.ID] = item
	r.order = append(r.order, item.ID)
	return item, nil
}

func (r *MemoryRepository) Update(_ context.Context, id int, input UpdateInput) (domain.HistoryEvent, error) {
	if _, ok := r.items[id]; !ok {
		return domain.HistoryEvent{}, &apperrors.NotFoundError{Resource: "history event"}
	}
	item := domain.HistoryEvent{
		ID:    id,
		Title: input.Title,
		Date:  input.EventYear,
		Event: input.Description,
	}
	r.items[id] = item
	return item, nil
}

func (r *MemoryRepository) Delete(_ context.Context, id int) error {
	if _, ok := r.items[id]; !ok {
		return &apperrors.NotFoundError{Resource: "history event"}
	}
	delete(r.items, id)
	r.order = slices.DeleteFunc(r.order, func(itemID int) bool { return itemID == id })
	return nil
}
