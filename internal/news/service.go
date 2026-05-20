package news

import (
	"context"
	"strconv"
	"strings"
	"sync"
	"time"

	"apelsin-esports/internal/apperrors"
	"apelsin-esports/internal/domain"
	"apelsin-esports/internal/games"
)

type Repository interface {
	List(context.Context, ListOptions) ([]domain.NewsArticle, int, error)
	ListFeatured(context.Context, int) ([]domain.NewsArticle, error)
	Get(context.Context, int) (domain.NewsArticle, error)
	Create(context.Context, CreateInput) (domain.NewsArticle, error)
	Update(context.Context, int, UpdateInput) (domain.NewsArticle, error)
	Delete(context.Context, int) error
}

type ListOptions struct {
	Game    string
	Page    int
	PerPage int
}

type CreateInput struct {
	Title       string
	Game        string
	Summary     string
	Body        string
	Image       string
	Featured    bool
	PublishedAt string
}

type UpdateInput = CreateInput

type ListResult struct {
	Items      []domain.NewsArticle
	Total      int
	Page       int
	PerPage    int
	TotalPages int
}

type Service struct {
	repo    Repository
	cacheMu sync.RWMutex
	cache   map[int]domain.NewsArticle
}

func NewService(repo Repository) *Service {
	return &Service{
		repo:  repo,
		cache: make(map[int]domain.NewsArticle),
	}
}

func (s *Service) List(ctx context.Context, game string) ([]domain.NewsArticle, error) {
	result, err := s.ListPage(ctx, ListOptions{
		Game:    games.NormalizeSlug(game, true),
		Page:    1,
		PerPage: 100,
	})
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
		options.PerPage = 10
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

func (s *Service) ListFeatured(ctx context.Context, limit int) ([]domain.NewsArticle, error) {
	if limit <= 0 {
		limit = 3
	}
	return s.repo.ListFeatured(ctx, limit)
}

func (s *Service) Get(ctx context.Context, id int) (domain.NewsArticle, error) {
	if id <= 0 {
		return domain.NewsArticle{}, &apperrors.NotFoundError{Resource: "news article"}
	}
	s.cacheMu.RLock()
	item, ok := s.cache[id]
	s.cacheMu.RUnlock()
	if ok {
		return item, nil
	}

	item, err := s.repo.Get(ctx, id)
	if err != nil {
		return domain.NewsArticle{}, err
	}

	s.cacheMu.Lock()
	s.cache[id] = item
	s.cacheMu.Unlock()
	return item, nil
}

func (s *Service) Create(ctx context.Context, input CreateInput) (domain.NewsArticle, error) {
	validated, err := ValidateInput(input)
	if err != nil {
		return domain.NewsArticle{}, err
	}
	item, err := s.repo.Create(ctx, validated)
	if err != nil {
		return domain.NewsArticle{}, err
	}
	s.cacheMu.Lock()
	s.cache[item.ID] = item
	s.cacheMu.Unlock()
	return item, nil
}

func (s *Service) Update(ctx context.Context, id int, input UpdateInput) (domain.NewsArticle, error) {
	if id <= 0 {
		return domain.NewsArticle{}, &apperrors.NotFoundError{Resource: "news article"}
	}
	validated, err := ValidateInput(CreateInput(input))
	if err != nil {
		return domain.NewsArticle{}, err
	}
	item, err := s.repo.Update(ctx, id, UpdateInput(validated))
	if err != nil {
		return domain.NewsArticle{}, err
	}
	s.cacheMu.Lock()
	s.cache[item.ID] = item
	s.cacheMu.Unlock()
	return item, nil
}

func (s *Service) Delete(ctx context.Context, id int) error {
	if id <= 0 {
		return &apperrors.NotFoundError{Resource: "news article"}
	}
	if err := s.repo.Delete(ctx, id); err != nil {
		return err
	}
	s.cacheMu.Lock()
	delete(s.cache, id)
	s.cacheMu.Unlock()
	return nil
}

func ValidateInput(input CreateInput) (CreateInput, error) {
	out := CreateInput{
		Title:       strings.TrimSpace(input.Title),
		Game:        games.NormalizeSlug(input.Game, false),
		Summary:     strings.TrimSpace(input.Summary),
		Body:        strings.TrimSpace(input.Body),
		Image:       strings.TrimSpace(input.Image),
		Featured:    input.Featured,
		PublishedAt: strings.TrimSpace(input.PublishedAt),
	}

	fields := make(map[string]string)
	if len([]rune(out.Title)) < 3 {
		fields["title"] = "Минимум 3 символа."
	}
	if out.Game == "" {
		fields["game"] = "Выберите дисциплину."
	}
	if len([]rune(out.Summary)) < 10 {
		fields["summary"] = "Краткое описание слишком короткое."
	}
	if len([]rune(out.Body)) < 20 {
		fields["body"] = "Текст статьи слишком короткий."
	}
	if out.PublishedAt == "" {
		out.PublishedAt = time.Now().Format("2006-01-02")
	}
	if _, err := time.Parse("2006-01-02", out.PublishedAt); err != nil {
		fields["publishedAt"] = "Некорректная дата."
	}

	if len(fields) > 0 {
		return CreateInput{}, &apperrors.ValidationError{
			Message: "Проверьте поля формы новости.",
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
