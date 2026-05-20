package games

import (
	"context"
	"slices"
	"strings"

	"apelsin-esports/internal/apperrors"
	"apelsin-esports/internal/domain"
)

type MemoryRepository struct {
	items  map[int]domain.Game
	order  []int
	nextID int
}

func NewMemoryRepository(items []domain.Game) *MemoryRepository {
	repo := &MemoryRepository{
		items:  make(map[int]domain.Game, len(items)),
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

func (r *MemoryRepository) List(_ context.Context, options ListOptions) ([]domain.Game, int, error) {
	items := make([]domain.Game, 0, len(r.order))
	for _, id := range r.order {
		items = append(items, r.items[id])
	}
	slices.SortFunc(items, func(left, right domain.Game) int {
		return strings.Compare(left.Name, right.Name)
	})

	total := len(items)
	start := (options.Page - 1) * options.PerPage
	if start > total {
		return []domain.Game{}, total, nil
	}
	end := min(start+options.PerPage, total)
	return items[start:end], total, nil
}

func (r *MemoryRepository) Get(_ context.Context, id int) (domain.Game, error) {
	item, ok := r.items[id]
	if !ok {
		return domain.Game{}, &apperrors.NotFoundError{Resource: "game"}
	}
	return item, nil
}

func (r *MemoryRepository) Create(_ context.Context, input CreateInput) (domain.Game, error) {
	for _, item := range r.items {
		if strings.EqualFold(item.Slug, input.Slug) {
			return domain.Game{}, &apperrors.ConflictError{Message: "Дисциплина с таким slug уже существует."}
		}
		if strings.EqualFold(item.Name, input.Name) {
			return domain.Game{}, &apperrors.ConflictError{Message: "Дисциплина с таким названием уже существует."}
		}
	}

	item := domain.Game{
		ID:   r.nextID,
		Slug: input.Slug,
		Name: input.Name,
	}
	r.nextID++
	r.items[item.ID] = item
	r.order = append(r.order, item.ID)
	return item, nil
}

func (r *MemoryRepository) Update(_ context.Context, id int, input UpdateInput) (domain.Game, error) {
	if _, ok := r.items[id]; !ok {
		return domain.Game{}, &apperrors.NotFoundError{Resource: "game"}
	}
	for _, item := range r.items {
		if item.ID == id {
			continue
		}
		if strings.EqualFold(item.Slug, input.Slug) {
			return domain.Game{}, &apperrors.ConflictError{Message: "Дисциплина с таким slug уже существует."}
		}
		if strings.EqualFold(item.Name, input.Name) {
			return domain.Game{}, &apperrors.ConflictError{Message: "Дисциплина с таким названием уже существует."}
		}
	}
	item := domain.Game{
		ID:   id,
		Slug: input.Slug,
		Name: input.Name,
	}
	r.items[id] = item
	return item, nil
}

func (r *MemoryRepository) Delete(_ context.Context, id int) error {
	if _, ok := r.items[id]; !ok {
		return &apperrors.NotFoundError{Resource: "game"}
	}
	delete(r.items, id)
	r.order = slices.DeleteFunc(r.order, func(itemID int) bool { return itemID == id })
	return nil
}
