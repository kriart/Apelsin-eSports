package players

import (
	"context"
	"slices"
	"strings"

	"apelsin-esports/internal/apperrors"
	"apelsin-esports/internal/domain"
)

type MemoryRepository struct {
	items  map[int]domain.Player
	order  []int
	nextID int
	teams  map[int]domain.Team
}

func NewMemoryRepository(items []domain.Player, teams []domain.Team) *MemoryRepository {
	repo := &MemoryRepository{
		items:  make(map[int]domain.Player, len(items)),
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

func (r *MemoryRepository) List(_ context.Context, options ListOptions) ([]domain.Player, int, error) {
	items := make([]domain.Player, 0, len(r.order))
	for _, id := range r.order {
		item := r.items[id]
		if options.TeamID > 0 && item.TeamID != options.TeamID {
			continue
		}
		if options.Game != "" && options.Game != "all" && item.Game != options.Game {
			continue
		}
		items = append(items, item)
	}
	slices.SortFunc(items, func(left, right domain.Player) int {
		return strings.Compare(left.Nickname, right.Nickname)
	})
	total := len(items)
	start := (options.Page - 1) * options.PerPage
	if start > total {
		return []domain.Player{}, total, nil
	}
	end := min(start+options.PerPage, total)
	return items[start:end], total, nil
}

func (r *MemoryRepository) Get(_ context.Context, id int) (domain.Player, error) {
	item, ok := r.items[id]
	if !ok {
		return domain.Player{}, &apperrors.NotFoundError{Resource: "player"}
	}
	return item, nil
}

func (r *MemoryRepository) Create(_ context.Context, input CreateInput) (domain.Player, error) {
	for _, item := range r.items {
		if strings.EqualFold(item.Nickname, input.Nickname) {
			return domain.Player{}, &apperrors.ConflictError{Message: "Игрок с таким никнеймом уже существует."}
		}
	}
	team := r.teams[input.TeamID]
	item := domain.Player{
		ID:       r.nextID,
		TeamID:   team.ID,
		TeamName: team.Name,
		Name:     input.Name,
		Nickname: input.Nickname,
		Game:     team.Game,
		Rating:   input.Rating,
		Photo:    input.Photo,
		Social:   map[string]string{},
	}
	r.nextID++
	r.items[item.ID] = item
	r.order = append(r.order, item.ID)
	return item, nil
}

func (r *MemoryRepository) Update(_ context.Context, id int, input UpdateInput) (domain.Player, error) {
	if _, ok := r.items[id]; !ok {
		return domain.Player{}, &apperrors.NotFoundError{Resource: "player"}
	}
	team := r.teams[input.TeamID]
	item := r.items[id]
	item.TeamID = team.ID
	item.TeamName = team.Name
	item.Game = team.Game
	item.Name = input.Name
	item.Nickname = input.Nickname
	item.Rating = input.Rating
	item.Photo = input.Photo
	r.items[id] = item
	return item, nil
}

func (r *MemoryRepository) Delete(_ context.Context, id int) error {
	if _, ok := r.items[id]; !ok {
		return &apperrors.NotFoundError{Resource: "player"}
	}
	delete(r.items, id)
	r.order = slices.DeleteFunc(r.order, func(itemID int) bool { return itemID == id })
	return nil
}
