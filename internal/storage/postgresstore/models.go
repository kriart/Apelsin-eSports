package postgresstore

import (
	"time"

	"github.com/uptrace/bun"
)

type GameRecord struct {
	bun.BaseModel `bun:"table:games"`
	ID            int64  `bun:",pk,autoincrement"`
	Slug          string `bun:",notnull,unique"`
	Name          string `bun:",notnull,unique"`
}

type teamRecord struct {
	bun.BaseModel `bun:"table:teams"`
	ID            int64     `bun:",pk,autoincrement"`
	GameID        int64     `bun:"game_id,notnull"`
	Name          string    `bun:",notnull"`
	Description   string    `bun:",nullzero"`
	CreatedAt     time.Time `bun:"created_at,nullzero,notnull,default:current_timestamp"`
}

type playerRecord struct {
	bun.BaseModel `bun:"table:players"`
	ID            int64     `bun:",pk,autoincrement"`
	FullName      string    `bun:"full_name,notnull"`
	Nickname      string    `bun:",notnull,unique"`
	Rating        string    `bun:",nullzero"`
	PhotoURL      string    `bun:"photo_url,nullzero"`
	CreatedAt     time.Time `bun:"created_at,nullzero,notnull,default:current_timestamp"`
}

type teamMembershipRecord struct {
	bun.BaseModel `bun:"table:team_memberships"`
	ID            int64     `bun:",pk,autoincrement"`
	TeamID        int64     `bun:"team_id,notnull"`
	PlayerID      int64     `bun:"player_id,notnull"`
	Role          string    `bun:",nullzero"`
	JoinedAt      time.Time `bun:"joined_at,nullzero"`
}

type playerSocialLinkRecord struct {
	bun.BaseModel `bun:"table:player_social_links"`
	ID            int64  `bun:",pk,autoincrement"`
	PlayerID      int64  `bun:"player_id,notnull"`
	Platform      string `bun:",notnull"`
	URL           string `bun:",notnull"`
}

type matchRecord struct {
	bun.BaseModel `bun:"table:matches"`
	ID            int64     `bun:",pk,autoincrement"`
	LegacyID      int64     `bun:"legacy_id,notnull,unique"`
	TeamID        int64     `bun:"team_id,notnull"`
	Opponent      string    `bun:",notnull"`
	EventName     string    `bun:"event_name,notnull"`
	MatchDate     time.Time `bun:"match_date,notnull"`
	Status        string    `bun:",notnull"`
	Score         string    `bun:",nullzero"`
	CreatedAt     time.Time `bun:"created_at,nullzero,notnull,default:current_timestamp"`
}

type matchTeamRecord struct {
	bun.BaseModel `bun:"table:match_teams"`
	ID            int64  `bun:",pk,autoincrement"`
	MatchID       int64  `bun:"match_id,notnull"`
	Name          string `bun:",notnull"`
	SortOrder     int    `bun:"sort_order,notnull"`
}

type matchPlayerStatRecord struct {
	bun.BaseModel `bun:"table:match_player_stats"`
	ID            int64  `bun:",pk,autoincrement"`
	MatchTeamID   int64  `bun:"match_team_id,notnull"`
	PlayerID      *int64 `bun:"player_id"`
	Nickname      string `bun:",notnull"`
	Kills         string `bun:",nullzero"`
	Deaths        string `bun:",nullzero"`
	Assists       string `bun:",nullzero"`
	SortOrder     int    `bun:"sort_order,notnull"`
}

type newsArticleRecord struct {
	bun.BaseModel `bun:"table:news_articles"`
	ID            int64     `bun:",pk,autoincrement"`
	LegacyID      int64     `bun:"legacy_id,notnull,unique"`
	GameID        *int64    `bun:"game_id"`
	Title         string    `bun:",notnull"`
	Summary       string    `bun:",notnull"`
	Body          string    `bun:",notnull"`
	ImageURL      string    `bun:"image_url,nullzero"`
	Featured      bool      `bun:",notnull"`
	PublishedAt   time.Time `bun:"published_at,notnull"`
	CreatedAt     time.Time `bun:"created_at,nullzero,notnull,default:current_timestamp"`
}

type historyEventRecord struct {
	bun.BaseModel `bun:"table:history_events"`
	ID            int64     `bun:",pk,autoincrement"`
	Title         string    `bun:",notnull"`
	Description   string    `bun:",notnull"`
	EventYear     int       `bun:"event_year,notnull"`
	CreatedAt     time.Time `bun:"created_at,nullzero,notnull,default:current_timestamp"`
}
