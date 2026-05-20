package teams

import (
	"context"
	"strconv"
	"strings"

	"apelsin-esports/internal/apperrors"
	"apelsin-esports/internal/domain"
	"apelsin-esports/internal/games"
)

type Repository interface {
	List(context.Context, ListOptions) ([]domain.Team, int, error)
	Get(context.Context, int) (domain.Team, error)
	Create(context.Context, CreateInput) (domain.Team, error)
	Update(context.Context, int, UpdateInput) (domain.Team, error)
	Delete(context.Context, int) error
}

type ListOptions struct {
	Game    string
	Page    int
	PerPage int
}

type CreateInput struct {
	Game        string
	Name        string
	Description string
}

type UpdateInput = CreateInput

type ListResult struct {
	Items      []domain.Team
	Total      int
	Page       int
	PerPage    int
	TotalPages int
}

type Service struct {
	repo Repository
}

func NewService(repo Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) List(ctx context.Context, game string) ([]domain.Team, error) {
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
	return ListResult{
		Items:      items,
		Total:      total,
		Page:       options.Page,
		PerPage:    options.PerPage,
		TotalPages: totalPages,
	}, nil
}

func (s *Service) Get(ctx context.Context, id int) (domain.Team, error) {
	if id <= 0 {
		return domain.Team{}, &apperrors.NotFoundError{Resource: "team"}
	}
	return s.repo.Get(ctx, id)
}

func (s *Service) Create(ctx context.Context, input CreateInput) (domain.Team, error) {
	validated, err := ValidateInput(input)
	if err != nil {
		return domain.Team{}, err
	}
	return s.repo.Create(ctx, validated)
}

func (s *Service) Update(ctx context.Context, id int, input UpdateInput) (domain.Team, error) {
	if id <= 0 {
		return domain.Team{}, &apperrors.NotFoundError{Resource: "team"}
	}
	validated, err := ValidateInput(CreateInput(input))
	if err != nil {
		return domain.Team{}, err
	}
	return s.repo.Update(ctx, id, UpdateInput(validated))
}

func (s *Service) Delete(ctx context.Context, id int) error {
	if id <= 0 {
		return &apperrors.NotFoundError{Resource: "team"}
	}
	return s.repo.Delete(ctx, id)
}

func ValidateInput(input CreateInput) (CreateInput, error) {
	out := CreateInput{
		Game:        games.NormalizeSlug(input.Game, false),
		Name:        strings.TrimSpace(input.Name),
		Description: strings.TrimSpace(input.Description),
	}

	fields := map[string]string{}
	if out.Game == "" {
		fields["game"] = "Выберите дисциплину."
	}
	if len([]rune(out.Name)) < 3 {
		fields["name"] = "Минимум 3 символа."
	}
	if len([]rune(out.Description)) < 5 {
		fields["description"] = "Описание слишком короткое."
	}
	if len(fields) > 0 {
		return CreateInput{}, &apperrors.ValidationError{
			Message: "Проверьте поля команды.",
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
