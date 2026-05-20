package history

import (
	"context"
	"strconv"
	"strings"

	"apelsin-esports/internal/apperrors"
	"apelsin-esports/internal/domain"
)

type Repository interface {
	List(context.Context, ListOptions) ([]domain.HistoryEvent, int, error)
	Get(context.Context, int) (domain.HistoryEvent, error)
	Create(context.Context, CreateInput) (domain.HistoryEvent, error)
	Update(context.Context, int, UpdateInput) (domain.HistoryEvent, error)
	Delete(context.Context, int) error
}

type ListOptions struct {
	Page    int
	PerPage int
}

type CreateInput struct {
	Title       string
	Description string
	EventYear   string
}

type UpdateInput = CreateInput

type ListResult struct {
	Items      []domain.HistoryEvent
	Total      int
	Page       int
	PerPage    int
	TotalPages int
}

type Service struct {
	repo Repository
}

func NewService(repo Repository) *Service { return &Service{repo: repo} }

func (s *Service) List(ctx context.Context) ([]domain.HistoryEvent, error) {
	result, err := s.ListPage(ctx, ListOptions{Page: 1, PerPage: 200})
	if err != nil {
		return nil, err
	}
	return result.Items, nil
}

func (s *Service) ListPage(ctx context.Context, options ListOptions) (ListResult, error) {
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

func (s *Service) Get(ctx context.Context, id int) (domain.HistoryEvent, error) {
	if id <= 0 {
		return domain.HistoryEvent{}, &apperrors.NotFoundError{Resource: "history event"}
	}
	return s.repo.Get(ctx, id)
}

func (s *Service) Create(ctx context.Context, input CreateInput) (domain.HistoryEvent, error) {
	validated, err := ValidateInput(input)
	if err != nil {
		return domain.HistoryEvent{}, err
	}
	return s.repo.Create(ctx, validated)
}

func (s *Service) Update(ctx context.Context, id int, input UpdateInput) (domain.HistoryEvent, error) {
	if id <= 0 {
		return domain.HistoryEvent{}, &apperrors.NotFoundError{Resource: "history event"}
	}
	validated, err := ValidateInput(CreateInput(input))
	if err != nil {
		return domain.HistoryEvent{}, err
	}
	return s.repo.Update(ctx, id, UpdateInput(validated))
}

func (s *Service) Delete(ctx context.Context, id int) error {
	if id <= 0 {
		return &apperrors.NotFoundError{Resource: "history event"}
	}
	return s.repo.Delete(ctx, id)
}

func ValidateInput(input CreateInput) (CreateInput, error) {
	out := CreateInput{
		Title:       strings.TrimSpace(input.Title),
		Description: strings.TrimSpace(input.Description),
		EventYear:   strings.TrimSpace(input.EventYear),
	}
	fields := map[string]string{}
	if len([]rune(out.Title)) < 3 {
		fields["title"] = "Минимум 3 символа."
	}
	if len([]rune(out.Description)) < 5 {
		fields["description"] = "Описание слишком короткое."
	}
	year, err := strconv.Atoi(out.EventYear)
	if err != nil || year < 1900 || year > 2100 {
		fields["eventYear"] = "Введите корректный год."
	}
	if len(fields) > 0 {
		return CreateInput{}, &apperrors.ValidationError{
			Message: "Проверьте поля события истории.",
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
