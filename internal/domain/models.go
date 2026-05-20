package domain

type SiteData struct {
	Games   []Game         `json:"games"`
	Teams   []Team         `json:"teams"`
	News    []NewsArticle  `json:"news"`
	Players []Player       `json:"players"`
	Matches []Match        `json:"matches"`
	History []HistoryEvent `json:"history"`
}

type Game struct {
	ID   int    `json:"id"`
	Slug string `json:"slug"`
	Name string `json:"name"`
}

type Team struct {
	ID          int    `json:"id"`
	GameID      int    `json:"gameId"`
	Game        string `json:"game"`
	Name        string `json:"name"`
	Description string `json:"description"`
}

type NewsArticle struct {
	ID       int    `json:"id"`
	Title    string `json:"title"`
	Date     string `json:"date"`
	Game     string `json:"game"`
	Content  string `json:"content"`
	Body     string `json:"body"`
	Image    string `json:"image"`
	Featured bool   `json:"featured"`
}

type Player struct {
	ID       int               `json:"id"`
	TeamID   int               `json:"teamId"`
	TeamName string            `json:"teamName"`
	Name     string            `json:"name"`
	Nickname string            `json:"nickname"`
	Game     string            `json:"game"`
	Rating   any               `json:"rating"`
	Photo    string            `json:"photo"`
	Social   map[string]string `json:"social"`
}

type Match struct {
	ID       int         `json:"id"`
	TeamID   int         `json:"teamId"`
	Game     string      `json:"game"`
	Opponent string      `json:"opponent"`
	Date     string      `json:"date"`
	Event    string      `json:"event"`
	Status   string      `json:"status"`
	Score    string      `json:"score"`
	Teams    []MatchTeam `json:"teams"`
}

type MatchTeam struct {
	Name    string        `json:"name"`
	Players []MatchPlayer `json:"players"`
}

type MatchPlayer struct {
	Nickname string `json:"nickname"`
	Kills    any    `json:"kills"`
	Deaths   any    `json:"deaths"`
	Assists  any    `json:"assists"`
}

type HistoryEvent struct {
	ID    int    `json:"id"`
	Title string `json:"title"`
	Date  string `json:"date"`
	Event string `json:"event"`
}

type Comment struct {
	ID            int    `json:"id"`
	NewsArticleID int    `json:"newsArticleId"`
	AuthorName    string `json:"authorName"`
	Body          string `json:"body"`
	CreatedAt     string `json:"createdAt"`
	UpdatedAt     string `json:"updatedAt"`
}

type SessionState struct {
	Authenticated bool
	UserName      string
	Email         string
	Role          string
}

type AppUser struct {
	ID             int
	ProviderUserID string
	Email          string
	DisplayName    string
	Role           string
}
