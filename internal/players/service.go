package players

import (
	"context"
	"strconv"
	"strings"

	"apelsin-esports/internal/apperrors"
	"apelsin-esports/internal/domain"
	"apelsin-esports/internal/games"
)

type Repository interface {
	List(context.Context, ListOptions) ([]domain.Player, int, error)
	Get(context.Context, int) (domain.Player, error)
	Create(context.Context, CreateInput) (domain.Player, error)
	Update(context.Context, int, UpdateInput) (domain.Player, error)
	Delete(context.Context, int) error
}

type ListOptions struct {
	Game    string
	TeamID  int
	Page    int
	PerPage int
}

type CreateInput struct {
	TeamID   int
	Name     string
	Nickname string
	Rating   string
	Photo    string
}

type UpdateInput = CreateInput

type ListResult struct {
	Items      []domain.Player
	Total      int
	Page       int
	PerPage    int
	TotalPages int
}

type Service struct {
	repo Repository
}

func NewService(repo Repository) *Service { return &Service{repo: repo} }

func (s *Service) ListByGame(ctx context.Context, game string) ([]domain.Player, error) {
	result, err := s.ListPage(ctx, ListOptions{Game: game, Page: 1, PerPage: 200})
	if err != nil {
		return nil, err
	}
	return result.Items, nil
}

func (s *Service) ListPage(ctx context.Context, options ListOptions) (ListResult, error) {
	options.Game = games.NormalizeSlug(options.Game, true)
	if options.Page <= 0 {
		options.Page = 1
	}
	if options.PerPage <= 0 {
		options.PerPage = 20
	}
	items, total, err := s.repo.List(ctx, options)
	if err != nil {
		return ListResult{}, err
	}
	totalPages := 1
	if total > 0 {
		totalPages = (total + options.PerPage - 1) / options.PerPage
	}
	return ListResult{Items: items, Total: total, Page: options.Page, PerPage: options.PerPage, TotalPages: totalPages}, nil
}

func (s *Service) Get(ctx context.Context, id int) (domain.Player, error) {
	if id <= 0 {
		return domain.Player{}, &apperrors.NotFoundError{Resource: "player"}
	}
	return s.repo.Get(ctx, id)
}

func (s *Service) Create(ctx context.Context, input CreateInput) (domain.Player, error) {
	validated, err := ValidateInput(input)
	if err != nil {
		return domain.Player{}, err
	}
	return s.repo.Create(ctx, validated)
}

func (s *Service) Update(ctx context.Context, id int, input UpdateInput) (domain.Player, error) {
	if id <= 0 {
		return domain.Player{}, &apperrors.NotFoundError{Resource: "player"}
	}
	validated, err := ValidateInput(CreateInput(input))
	if err != nil {
		return domain.Player{}, err
	}
	return s.repo.Update(ctx, id, UpdateInput(validated))
}

func (s *Service) Delete(ctx context.Context, id int) error {
	if id <= 0 {
		return &apperrors.NotFoundError{Resource: "player"}
	}
	return s.repo.Delete(ctx, id)
}

func ValidateInput(input CreateInput) (CreateInput, error) {
	out := CreateInput{
		TeamID:   input.TeamID,
		Name:     strings.TrimSpace(input.Name),
		Nickname: strings.TrimSpace(input.Nickname),
		Rating:   strings.TrimSpace(input.Rating),
		Photo:    strings.TrimSpace(input.Photo),
	}
	fields := map[string]string{}
	if out.TeamID <= 0 {
		fields["teamId"] = "Выберите команду."
	}
	if len([]rune(out.Name)) < 2 {
		fields["name"] = "Минимум 2 символа."
	}
	if len([]rune(out.Nickname)) < 2 {
		fields["nickname"] = "Минимум 2 символа."
	}
	if len(fields) > 0 {
		return CreateInput{}, &apperrors.ValidationError{
			Message: "Проверьте поля игрока.",
			Fields:  fields,
		}
	}
	return out, nil
}

func ParseID(value string) (int, bool) {
	id, err := strconv.Atoi(strings.TrimSpace(value))
	if err != nil || id <= 0 {
		return 0, false
	}
	return id, true
}
