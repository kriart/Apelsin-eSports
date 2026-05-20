package web

import "apelsin-esports/internal/domain"

type BasePageData struct {
	Title      string
	Page       string
	ElapsedTime string
	Session    domain.SessionState
	LoginURL   string
	LogoutURL  string
	Success    string
	CurrentURL string
}

type HomePageData struct {
	BasePageData
	Featured []domain.NewsArticle
	News     []domain.NewsArticle
	Game     string
	Games    []domain.Game
}

type NewsListPageData struct {
	BasePageData
	News        []domain.NewsArticle
	Game        string
	Games       []domain.Game
	CreateURL   string
	CurrentPage int
	TotalPages  int
}

type ArticlePageData struct {
	BasePageData
	Article          domain.NewsArticle
	Comments         []domain.Comment
	AddCommentURL    string
	CommentEventsURL string
	EditURL          string
	DeleteURL        string
	CommentFormURL   string
}

type NewsFormPageData struct {
	BasePageData
	FormTitle   string
	SubmitLabel string
	Action      string
	CancelURL   string
	Values      NewsFormValues
	Errors      map[string]string
	Games       []domain.Game
}

type NewsFormValues struct {
	Title       string
	Game        string
	Summary     string
	Body        string
	Image       string
	Featured    bool
	PublishedAt string
}

type RostersPageData struct {
	BasePageData
	Game       string
	Players    []domain.Player
	Past       []domain.Match
	Upcoming   []domain.Match
	Games      []domain.Game
	GamesURL   string
	TeamsURL   string
	PlayersURL string
	MatchesURL string
}

type HistoryPageData struct {
	BasePageData
	Items     []domain.HistoryEvent
	CreateURL string
}

type ContactsPageData struct {
	BasePageData
	Topics     []string
	Topic      string
	Name       string
	Email      string
	Message    string
	OtherTopic string
}

type AuthPageData struct {
	BasePageData
	FormTitle      string
	SubmitLabel    string
	Action         string
	AlternativeURL string
	AlternativeCTA string
	Next           string
	Values         AuthFormValues
	Error          string
}

type AuthFormValues struct {
	Email string
}

type CommentFormPageData struct {
	BasePageData
	FormTitle   string
	SubmitLabel string
	Action      string
	CancelURL   string
	Article     domain.NewsArticle
	Values      CommentFormValues
	Errors      map[string]string
}

type CommentFormValues struct {
	AuthorName string
	Body       string
}

type ErrorPageData struct {
	BasePageData
	StatusCode int
	Heading    string
	Message    string
}

type TeamsPageData struct {
	BasePageData
	Items       []domain.Team
	Game        string
	Games       []domain.Game
	CreateURL   string
	CurrentPage int
	TotalPages  int
}

type TeamPageData struct {
	BasePageData
	Item      domain.Team
	EditURL   string
	DeleteURL string
}

type TeamFormPageData struct {
	BasePageData
	FormTitle   string
	SubmitLabel string
	Action      string
	CancelURL   string
	Values      TeamFormValues
	Errors      map[string]string
	Games       []domain.Game
}

type TeamFormValues struct {
	Game        string
	Name        string
	Description string
}

type PlayersPageData struct {
	BasePageData
	Items       []domain.Player
	Game        string
	Games       []domain.Game
	CreateURL   string
	CurrentPage int
	TotalPages  int
	Teams       []domain.Team
}

type PlayerPageData struct {
	BasePageData
	Item      domain.Player
	EditURL   string
	DeleteURL string
}

type PlayerFormPageData struct {
	BasePageData
	FormTitle   string
	SubmitLabel string
	Action      string
	CancelURL   string
	Values      PlayerFormValues
	Errors      map[string]string
	Teams       []domain.Team
}

type PlayerFormValues struct {
	TeamID   int
	Name     string
	Nickname string
	Rating   string
	Photo    string
}

type MatchesPageData struct {
	BasePageData
	Items       []domain.Match
	Game        string
	Status      string
	Games       []domain.Game
	CreateURL   string
	CurrentPage int
	TotalPages  int
}

type MatchPageData struct {
	BasePageData
	Item      domain.Match
	EditURL   string
	DeleteURL string
}

type MatchFormPageData struct {
	BasePageData
	FormTitle   string
	SubmitLabel string
	Action      string
	CancelURL   string
	Values      MatchFormValues
	Errors      map[string]string
	Teams       []domain.Team
}

type MatchFormValues struct {
	TeamID   int
	Opponent string
	Event    string
	Date     string
	Status   string
	Score    string
}

type HistoryDetailPageData struct {
	BasePageData
	Item      domain.HistoryEvent
	EditURL   string
	DeleteURL string
}

type HistoryFormPageData struct {
	BasePageData
	FormTitle   string
	SubmitLabel string
	Action      string
	CancelURL   string
	Values      HistoryFormValues
	Errors      map[string]string
}

type HistoryFormValues struct {
	Title       string
	Description string
	EventYear   string
}

type GamesPageData struct {
	BasePageData
	Items       []domain.Game
	CreateURL   string
	CurrentPage int
	TotalPages  int
}

type GamePageData struct {
	BasePageData
	Item      domain.Game
	EditURL   string
	DeleteURL string
}

type GameFormPageData struct {
	BasePageData
	FormTitle   string
	SubmitLabel string
	Action      string
	CancelURL   string
	Values      GameFormValues
	Errors      map[string]string
}

type GameFormValues struct {
	Name string
	Slug string
}
