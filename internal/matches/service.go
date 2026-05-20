package matches

import (
	"context"
	"strconv"
	"strings"
	"time"

	"apelsin-esports/internal/apperrors"
	"apelsin-esports/internal/domain"
	"apelsin-esports/internal/games"
)

type Repository interface {
	List(context.Context, ListOptions) ([]domain.Match, int, error)
	Get(context.Context, int) (domain.Match, error)
	Create(context.Context, CreateInput) (domain.Match, error)
	Update(context.Context, int, UpdateInput) (domain.Match, error)
	Delete(context.Context, int) error
}

type ListOptions struct {
	Game    string
	Status  string
	Page    int
	PerPage int
}

type CreateInput struct {
	TeamID   int
	Opponent string
	Event    string
	Date     string
	Status   string
	Score    string
}

type UpdateInput = CreateInput

type ListResult struct {
	Items      []domain.Match
	Total      int
	Page       int
	PerPage    int
	TotalPages int
}

type Service struct {
	repo Repository
}

func NewService(repo Repository) *Service { return &Service{repo: repo} }

func (s *Service) ListByGame(ctx context.Context, game string) ([]domain.Match, error) {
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

func (s *Service) Get(ctx context.Context, id int) (domain.Match, error) {
	if id <= 0 {
		return domain.Match{}, &apperrors.NotFoundError{Resource: "match"}
	}
	return s.repo.Get(ctx, id)
}

func (s *Service) Create(ctx context.Context, input CreateInput) (domain.Match, error) {
	validated, err := ValidateInput(input)
	if err != nil {
		return domain.Match{}, err
	}
	return s.repo.Create(ctx, validated)
}

func (s *Service) Update(ctx context.Context, id int, input UpdateInput) (domain.Match, error) {
	if id <= 0 {
		return domain.Match{}, &apperrors.NotFoundError{Resource: "match"}
	}
	validated, err := ValidateInput(CreateInput(input))
	if err != nil {
		return domain.Match{}, err
	}
	return s.repo.Update(ctx, id, UpdateInput(validated))
}

func (s *Service) Delete(ctx context.Context, id int) error {
	if id <= 0 {
		return &apperrors.NotFoundError{Resource: "match"}
	}
	return s.repo.Delete(ctx, id)
}

func ValidateInput(input CreateInput) (CreateInput, error) {
	out := CreateInput{
		TeamID:   input.TeamID,
		Opponent: strings.TrimSpace(input.Opponent),
		Event:    strings.TrimSpace(input.Event),
		Date:     strings.TrimSpace(input.Date),
		Status:   strings.TrimSpace(input.Status),
		Score:    strings.TrimSpace(input.Score),
	}
	fields := map[string]string{}
	if out.TeamID <= 0 {
		fields["teamId"] = "Выберите команду."
	}
	if len([]rune(out.Opponent)) < 2 {
		fields["opponent"] = "Укажите соперника."
	}
	if len([]rune(out.Event)) < 3 {
		fields["event"] = "Укажите турнир."
	}
	if _, err := time.Parse("2006-01-02 15:04", out.Date); err != nil {
		fields["date"] = "Используйте формат ГГГГ-ММ-ДД ЧЧ:ММ."
	}
	switch out.Status {
	case "past", "upcoming":
	default:
		fields["status"] = "Допустимы только past и upcoming."
	}
	if len(fields) > 0 {
		return CreateInput{}, &apperrors.ValidationError{
			Message: "Проверьте поля матча.",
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
