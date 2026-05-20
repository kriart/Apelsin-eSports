package teams

import (
	"context"
	"hash/fnv"
	"slices"
	"strings"

	"apelsin-esports/internal/apperrors"
	"apelsin-esports/internal/domain"
)

type MemoryRepository struct {
	items  map[int]domain.Team
	order  []int
	nextID int
}

func NewMemoryRepository(items []domain.Team) *MemoryRepository {
	repo := &MemoryRepository{
		items:  make(map[int]domain.Team, len(items)),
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

func (r *MemoryRepository) List(_ context.Context, options ListOptions) ([]domain.Team, int, error) {
	items := make([]domain.Team, 0, len(r.order))
	for _, id := range r.order {
		item := r.items[id]
		if options.Game != "" && options.Game != "all" && item.Game != options.Game {
			continue
		}
		items = append(items, item)
	}
	slices.SortFunc(items, func(left, right domain.Team) int {
		return strings.Compare(left.Name, right.Name)
	})
	total := len(items)
	start := (options.Page - 1) * options.PerPage
	if start > total {
		return []domain.Team{}, total, nil
	}
	end := min(start+options.PerPage, total)
	return items[start:end], total, nil
}

func (r *MemoryRepository) Get(_ context.Context, id int) (domain.Team, error) {
	item, ok := r.items[id]
	if !ok {
		return domain.Team{}, &apperrors.NotFoundError{Resource: "team"}
	}
	return item, nil
}

func (r *MemoryRepository) Create(_ context.Context, input CreateInput) (domain.Team, error) {
	for _, item := range r.items {
		if strings.EqualFold(item.Name, input.Name) && item.Game == input.Game {
			return domain.Team{}, &apperrors.ConflictError{Message: "Команда с таким названием уже существует."}
		}
	}
	item := domain.Team{
		ID:          r.nextID,
		GameID:      gameID(input.Game),
		Game:        input.Game,
		Name:        input.Name,
		Description: input.Description,
	}
	r.nextID++
	r.items[item.ID] = item
	r.order = append(r.order, item.ID)
	return item, nil
}

func (r *MemoryRepository) Update(_ context.Context, id int, input UpdateInput) (domain.Team, error) {
	if _, ok := r.items[id]; !ok {
		return domain.Team{}, &apperrors.NotFoundError{Resource: "team"}
	}
	item := domain.Team{
		ID:          id,
		GameID:      gameID(input.Game),
		Game:        input.Game,
		Name:        input.Name,
		Description: input.Description,
	}
	r.items[id] = item
	return item, nil
}

func (r *MemoryRepository) Delete(_ context.Context, id int) error {
	if _, ok := r.items[id]; !ok {
		return &apperrors.NotFoundError{Resource: "team"}
	}
	delete(r.items, id)
	r.order = slices.DeleteFunc(r.order, func(itemID int) bool { return itemID == id })
	return nil
}

func gameID(game string) int {
	switch game {
	case "cs2":
		return 1
	case "dota2":
		return 2
	case "rl":
		return 3
	default:
		hash := fnv.New32a()
		_, _ = hash.Write([]byte(game))
		return int(hash.Sum32()%100000) + 1000
	}
}
