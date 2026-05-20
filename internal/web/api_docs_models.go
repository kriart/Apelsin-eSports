package web

type APIPaginationMetaDoc struct {
	Page       int `json:"page"`
	PerPage    int `json:"perPage"`
	Total      int `json:"total"`
	TotalPages int `json:"totalPages"`
}

type APIErrorBodyDoc struct {
	Code    string            `json:"code"`
	Message string            `json:"message"`
	Fields  map[string]string `json:"fields,omitempty"`
}

type APIErrorResponseDoc struct {
	Error APIErrorBodyDoc `json:"error"`
}

type APIGameDoc struct {
	ID   int    `json:"id"`
	Slug string `json:"slug"`
	Name string `json:"name"`
}

type APINewsArticleDoc struct {
	ID       int    `json:"id"`
	Title    string `json:"title"`
	Date     string `json:"date"`
	Game     string `json:"game"`
	Content  string `json:"content"`
	Body     string `json:"body"`
	Image    string `json:"image"`
	Featured bool   `json:"featured"`
}

type APICommentDoc struct {
	ID            int    `json:"id"`
	NewsArticleID int    `json:"newsArticleId"`
	AuthorName    string `json:"authorName"`
	Body          string `json:"body"`
	CreatedAt     string `json:"createdAt"`
	UpdatedAt     string `json:"updatedAt"`
}

type APITeamDoc struct {
	ID          int    `json:"id"`
	GameID      int    `json:"gameId"`
	Game        string `json:"game"`
	Name        string `json:"name"`
	Description string `json:"description"`
}

type APIPlayerDoc struct {
	ID       int               `json:"id"`
	TeamID   int               `json:"teamId"`
	TeamName string            `json:"teamName"`
	Name     string            `json:"name"`
	Nickname string            `json:"nickname"`
	Game     string            `json:"game"`
	Rating   string            `json:"rating"`
	Photo    string            `json:"photo"`
	Social   map[string]string `json:"social"`
}

type APIMatchPlayerDoc struct {
	Nickname string `json:"nickname"`
	Kills    string `json:"kills"`
	Deaths   string `json:"deaths"`
	Assists  string `json:"assists"`
}

type APIMatchTeamDoc struct {
	Name    string              `json:"name"`
	Players []APIMatchPlayerDoc `json:"players"`
}

type APIMatchDoc struct {
	ID       int               `json:"id"`
	TeamID   int               `json:"teamId"`
	Game     string            `json:"game"`
	Opponent string            `json:"opponent"`
	Date     string            `json:"date"`
	Event    string            `json:"event"`
	Status   string            `json:"status"`
	Score    string            `json:"score"`
	Teams    []APIMatchTeamDoc `json:"teams"`
}

type APIHistoryEventDoc struct {
	ID    int    `json:"id"`
	Title string `json:"title"`
	Date  string `json:"date"`
	Event string `json:"event"`
}

type APIGameResponseDoc struct {
	Data APIGameDoc `json:"data"`
}

type APINewsResponseDoc struct {
	Data APINewsArticleDoc `json:"data"`
}

type APICommentResponseDoc struct {
	Data APICommentDoc `json:"data"`
}

type APITeamResponseDoc struct {
	Data APITeamDoc `json:"data"`
}

type APIPlayerResponseDoc struct {
	Data APIPlayerDoc `json:"data"`
}

type APIMatchResponseDoc struct {
	Data APIMatchDoc `json:"data"`
}

type APIHistoryResponseDoc struct {
	Data APIHistoryEventDoc `json:"data"`
}

type APIPaginatedGamesResponseDoc struct {
	Data []APIGameDoc         `json:"data"`
	Meta APIPaginationMetaDoc `json:"meta"`
}

type APIPaginatedNewsResponseDoc struct {
	Data []APINewsArticleDoc  `json:"data"`
	Meta APIPaginationMetaDoc `json:"meta"`
}

type APIPaginatedCommentResponseDoc struct {
	Data []APICommentDoc      `json:"data"`
	Meta APIPaginationMetaDoc `json:"meta"`
}

type APIPaginatedTeamResponseDoc struct {
	Data []APITeamDoc         `json:"data"`
	Meta APIPaginationMetaDoc `json:"meta"`
}

type APIPaginatedPlayerResponseDoc struct {
	Data []APIPlayerDoc       `json:"data"`
	Meta APIPaginationMetaDoc `json:"meta"`
}

type APIPaginatedMatchResponseDoc struct {
	Data []APIMatchDoc        `json:"data"`
	Meta APIPaginationMetaDoc `json:"meta"`
}

type APIPaginatedHistoryResponseDoc struct {
	Data []APIHistoryEventDoc `json:"data"`
	Meta APIPaginationMetaDoc `json:"meta"`
}

type CreateGameRequestDoc struct {
	Name string `json:"name"`
	Slug string `json:"slug"`
}

type UpdateGameRequestDoc struct {
	Name string `json:"name"`
	Slug string `json:"slug"`
}

type CreateNewsRequestDoc struct {
	Title       string `json:"title"`
	Game        string `json:"game"`
	Summary     string `json:"summary"`
	Body        string `json:"body"`
	Image       string `json:"image"`
	Featured    bool   `json:"featured"`
	PublishedAt string `json:"publishedAt"`
}

type UpdateNewsRequestDoc struct {
	Title       string `json:"title"`
	Game        string `json:"game"`
	Summary     string `json:"summary"`
	Body        string `json:"body"`
	Image       string `json:"image"`
	Featured    bool   `json:"featured"`
	PublishedAt string `json:"publishedAt"`
}

type CreateCommentRequestDoc struct {
	AuthorName string `json:"authorName"`
	Body       string `json:"body"`
}

type UpdateCommentRequestDoc struct {
	AuthorName string `json:"authorName"`
	Body       string `json:"body"`
}

type CreateTeamRequestDoc struct {
	Game        string `json:"game"`
	Name        string `json:"name"`
	Description string `json:"description"`
}

type UpdateTeamRequestDoc struct {
	Game        string `json:"game"`
	Name        string `json:"name"`
	Description string `json:"description"`
}

type CreatePlayerRequestDoc struct {
	TeamID   int    `json:"teamId"`
	Name     string `json:"name"`
	Nickname string `json:"nickname"`
	Rating   string `json:"rating"`
	Photo    string `json:"photo"`
}

type UpdatePlayerRequestDoc struct {
	TeamID   int    `json:"teamId"`
	Name     string `json:"name"`
	Nickname string `json:"nickname"`
	Rating   string `json:"rating"`
	Photo    string `json:"photo"`
}

type CreateMatchRequestDoc struct {
	TeamID   int    `json:"teamId"`
	Opponent string `json:"opponent"`
	Event    string `json:"event"`
	Date     string `json:"date"`
	Status   string `json:"status"`
	Score    string `json:"score"`
}

type UpdateMatchRequestDoc struct {
	TeamID   int    `json:"teamId"`
	Opponent string `json:"opponent"`
	Event    string `json:"event"`
	Date     string `json:"date"`
	Status   string `json:"status"`
	Score    string `json:"score"`
}

type CreateHistoryRequestDoc struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	EventYear   string `json:"eventYear"`
}

type UpdateHistoryRequestDoc struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	EventYear   string `json:"eventYear"`
}
