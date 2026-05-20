package comments

import (
	"context"
	"strconv"
	"strings"

	"apelsin-esports/internal/apperrors"
	"apelsin-esports/internal/domain"
	"apelsin-esports/internal/news"
)

type Repository interface {
	ListByArticle(context.Context, int, ListOptions) ([]domain.Comment, int, error)
	Get(context.Context, int, int) (domain.Comment, error)
	Create(context.Context, int, CreateInput) (domain.Comment, error)
	Update(context.Context, int, int, UpdateInput) (domain.Comment, error)
	Delete(context.Context, int, int) error
}

type ListOptions struct {
	Page    int
	PerPage int
}

type CreateInput struct {
	AuthorName string
	Body       string
}

type UpdateInput = CreateInput

type ListResult struct {
	Items      []domain.Comment
	Total      int
	Page       int
	PerPage    int
	TotalPages int
}

type Service struct {
	repo Repository
	news *news.Service
	sse  *Broker
}

func NewService(repo Repository, newsService *news.Service, broker *Broker) *Service {
	return &Service{
		repo: repo,
		news: newsService,
		sse:  broker,
	}
}

func (s *Service) ListByArticle(ctx context.Context, articleID int) ([]domain.Comment, error) {
	result, _, err := s.ListPageByArticle(ctx, articleID, ListOptions{Page: 1, PerPage: 200})
	if err != nil {
		return nil, err
	}
	return result.Items, nil
}

func (s *Service) ListPageByArticle(ctx context.Context, articleID int, options ListOptions) (ListResult, domain.NewsArticle, error) {
	article, err := s.news.Get(ctx, articleID)
	if err != nil {
		return ListResult{}, domain.NewsArticle{}, err
	}

	if options.Page <= 0 {
		options.Page = 1
	}
	if options.PerPage <= 0 {
		options.PerPage = 10
	}

	items, total, err := s.repo.ListByArticle(ctx, article.ID, options)
	if err != nil {
		return ListResult{}, domain.NewsArticle{}, err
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
	}, article, nil
}

func (s *Service) Get(ctx context.Context, articleID int, commentID int) (domain.Comment, domain.NewsArticle, error) {
	article, err := s.news.Get(ctx, articleID)
	if err != nil {
		return domain.Comment{}, domain.NewsArticle{}, err
	}
	comment, err := s.repo.Get(ctx, article.ID, commentID)
	if err != nil {
		return domain.Comment{}, domain.NewsArticle{}, err
	}
	return comment, article, nil
}

func (s *Service) Create(ctx context.Context, articleID int, input CreateInput) (domain.Comment, domain.NewsArticle, error) {
	article, err := s.news.Get(ctx, articleID)
	if err != nil {
		return domain.Comment{}, domain.NewsArticle{}, err
	}

	validated, err := ValidateInput(input)
	if err != nil {
		return domain.Comment{}, domain.NewsArticle{}, err
	}

	comment, err := s.repo.Create(ctx, article.ID, validated)
	if err != nil {
		return domain.Comment{}, domain.NewsArticle{}, err
	}
	if s.sse != nil {
		s.sse.Publish(Event{Type: EventCreated, ArticleID: article.ID, CommentID: comment.ID, Message: "Добавлен новый комментарий."})
	}
	return comment, article, nil
}

func (s *Service) Update(ctx context.Context, articleID int, commentID int, input UpdateInput) (domain.Comment, domain.NewsArticle, error) {
	article, err := s.news.Get(ctx, articleID)
	if err != nil {
		return domain.Comment{}, domain.NewsArticle{}, err
	}

	validated, err := ValidateInput(CreateInput(input))
	if err != nil {
		return domain.Comment{}, domain.NewsArticle{}, err
	}

	comment, err := s.repo.Update(ctx, article.ID, commentID, UpdateInput(validated))
	if err != nil {
		return domain.Comment{}, domain.NewsArticle{}, err
	}
	if s.sse != nil {
		s.sse.Publish(Event{Type: EventUpdated, ArticleID: article.ID, CommentID: comment.ID, Message: "Комментарий обновлён."})
	}
	return comment, article, nil
}

func (s *Service) Delete(ctx context.Context, articleID int, commentID int) (domain.NewsArticle, error) {
	article, err := s.news.Get(ctx, articleID)
	if err != nil {
		return domain.NewsArticle{}, err
	}

	if err := s.repo.Delete(ctx, article.ID, commentID); err != nil {
		return domain.NewsArticle{}, err
	}
	if s.sse != nil {
		s.sse.Publish(Event{Type: EventDeleted, ArticleID: article.ID, CommentID: commentID, Message: "Комментарий удалён."})
	}
	return article, nil
}

func (s *Service) Subscribe(ctx context.Context, articleID int) (<-chan Event, func(), error) {
	article, err := s.news.Get(ctx, articleID)
	if err != nil {
		return nil, nil, err
	}
	events, unsubscribe := s.sse.Subscribe(article.ID)
	return events, unsubscribe, nil
}

func ValidateInput(input CreateInput) (CreateInput, error) {
	out := CreateInput{
		AuthorName: strings.TrimSpace(input.AuthorName),
		Body:       strings.TrimSpace(input.Body),
	}

	fields := make(map[string]string)
	if len([]rune(out.AuthorName)) < 2 {
		fields["authorName"] = "Укажите имя автора."
	}
	if len([]rune(out.Body)) < 3 {
		fields["body"] = "Комментарий слишком короткий."
	}
	if len([]rune(out.Body)) > 2000 {
		fields["body"] = "Комментарий слишком длинный."
	}

	if len(fields) > 0 {
		return CreateInput{}, &apperrors.ValidationError{
			Message: "Проверьте поля комментария.",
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
