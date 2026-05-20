package matches

import (
	"context"
	"slices"
	"strings"

	"apelsin-esports/internal/apperrors"
	"apelsin-esports/internal/domain"
)

type MemoryRepository struct {
	items  map[int]domain.Match
	order  []int
	nextID int
	teams  map[int]domain.Team
}

func NewMemoryRepository(items []domain.Match, teams []domain.Team) *MemoryRepository {
	repo := &MemoryRepository{
		items:  make(map[int]domain.Match, len(items)),
		order:  make([]int, 0, len(items)),
		nextID: 1,
		teams:  make(map[int]domain.Team, len(teams)),
	}
	for _, team := range teams {
		repo.teams[team.ID] = team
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

func (r *MemoryRepository) List(_ context.Context, options ListOptions) ([]domain.Match, int, error) {
	items := make([]domain.Match, 0, len(r.order))
	for _, id := range r.order {
		item := r.items[id]
		if options.Game != "" && options.Game != "all" && item.Game != options.Game {
			continue
		}
		if options.Status != "" && item.Status != options.Status {
			continue
		}
		items = append(items, item)
	}
	slices.SortFunc(items, func(left, right domain.Match) int {
		return strings.Compare(left.Date, right.Date)
	})
	total := len(items)
	start := (options.Page - 1) * options.PerPage
	if start > total {
		return []domain.Match{}, total, nil
	}
	end := min(start+options.PerPage, total)
	return items[start:end], total, nil
}

func (r *MemoryRepository) Get(_ context.Context, id int) (domain.Match, error) {
	item, ok := r.items[id]
	if !ok {
		return domain.Match{}, &apperrors.NotFoundError{Resource: "match"}
	}
	return item, nil
}

func (r *MemoryRepository) Create(_ context.Context, input CreateInput) (domain.Match, error) {
	team := r.teams[input.TeamID]
	item := domain.Match{
		ID:       r.nextID,
		TeamID:   team.ID,
		Game:     team.Game,
		Opponent: input.Opponent,
		Date:     input.Date,
		Event:    input.Event,
		Status:   input.Status,
		Score:    input.Score,
	}
	r.nextID++
	r.items[item.ID] = item
	r.order = append(r.order, item.ID)
	return item, nil
}

func (r *MemoryRepository) Update(_ context.Context, id int, input UpdateInput) (domain.Match, error) {
	if _, ok := r.items[id]; !ok {
		return domain.Match{}, &apperrors.NotFoundError{Resource: "match"}
	}
	team := r.teams[input.TeamID]
	item := r.items[id]
	item.TeamID = team.ID
	item.Game = team.Game
	item.Opponent = input.Opponent
	item.Date = input.Date
	item.Event = input.Event
	item.Status = input.Status
	item.Score = input.Score
	r.items[id] = item
	return item, nil
}

func (r *MemoryRepository) Delete(_ context.Context, id int) error {
	if _, ok := r.items[id]; !ok {
		return &apperrors.NotFoundError{Resource: "match"}
	}
	delete(r.items, id)
	r.order = slices.DeleteFunc(r.order, func(itemID int) bool { return itemID == id })
	return nil
}
