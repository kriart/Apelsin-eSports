package games

import (
	"context"
	"strconv"
	"strings"

	"apelsin-esports/internal/apperrors"
	"apelsin-esports/internal/domain"
)

type Repository interface {
	List(context.Context, ListOptions) ([]domain.Game, int, error)
	Get(context.Context, int) (domain.Game, error)
	Create(context.Context, CreateInput) (domain.Game, error)
	Update(context.Context, int, UpdateInput) (domain.Game, error)
	Delete(context.Context, int) error
}

type ListOptions struct {
	Page    int
	PerPage int
}

type CreateInput struct {
	Name string
	Slug string
}

type UpdateInput = CreateInput

type ListResult struct {
	Items      []domain.Game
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

func (s *Service) List(ctx context.Context) ([]domain.Game, error) {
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

	return ListResult{
		Items:      items,
		Total:      total,
		Page:       options.Page,
		PerPage:    options.PerPage,
		TotalPages: totalPages,
	}, nil
}

func (s *Service) Get(ctx context.Context, id int) (domain.Game, error) {
	if id <= 0 {
		return domain.Game{}, &apperrors.NotFoundError{Resource: "game"}
	}
	return s.repo.Get(ctx, id)
}

func (s *Service) Create(ctx context.Context, input CreateInput) (domain.Game, error) {
	validated, err := ValidateInput(input)
	if err != nil {
		return domain.Game{}, err
	}
	return s.repo.Create(ctx, validated)
}

func (s *Service) Update(ctx context.Context, id int, input UpdateInput) (domain.Game, error) {
	if id <= 0 {
		return domain.Game{}, &apperrors.NotFoundError{Resource: "game"}
	}
	validated, err := ValidateInput(CreateInput(input))
	if err != nil {
		return domain.Game{}, err
	}
	return s.repo.Update(ctx, id, validated)
}

func (s *Service) Delete(ctx context.Context, id int) error {
	if id <= 0 {
		return &apperrors.NotFoundError{Resource: "game"}
	}
	return s.repo.Delete(ctx, id)
}

func ValidateInput(input CreateInput) (CreateInput, error) {
	out := CreateInput{
		Name: strings.TrimSpace(input.Name),
		Slug: NormalizeSlug(input.Slug, false),
	}
	if out.Slug == "" {
		out.Slug = NormalizeSlug(out.Name, false)
	}

	fields := map[string]string{}
	if len([]rune(out.Name)) < 2 {
		fields["name"] = "Минимум 2 символа."
	}
	if out.Slug == "" {
		fields["slug"] = "Укажите корректный slug."
	}

	if len(fields) > 0 {
		return CreateInput{}, &apperrors.ValidationError{
			Message: "Проверьте поля дисциплины.",
			Fields:  fields,
		}
	}

	return out, nil
}

func NormalizeSlug(value string, allowAll bool) string {
	normalized := strings.ToLower(strings.TrimSpace(value))
	normalized = strings.NewReplacer("_", "-", " ", "-").Replace(normalized)

	var builder strings.Builder
	lastHyphen := false
	for _, r := range normalized {
		isLetter := r >= 'a' && r <= 'z'
		isDigit := r >= '0' && r <= '9'
		if isLetter || isDigit {
			builder.WriteRune(r)
			lastHyphen = false
			continue
		}
		if r == '-' && !lastHyphen && builder.Len() > 0 {
			builder.WriteRune(r)
			lastHyphen = true
		}
	}

	slug := strings.Trim(builder.String(), "-")
	if slug == "all" && !allowAll {
		return ""
	}
	if slug == "all" && allowAll {
		return "all"
	}
	if slug != "" {
		return slug
	}
	if allowAll {
		return "all"
	}
	return ""
}

func ParseID(value string) (int, bool) {
	id, err := strconv.Atoi(strings.TrimSpace(value))
	if err != nil || id <= 0 {
		return 0, false
	}
	return id, true
}
