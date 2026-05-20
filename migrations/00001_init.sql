-- +goose Up
CREATE TABLE games (
    id BIGSERIAL PRIMARY KEY,
    slug TEXT NOT NULL UNIQUE,
    name TEXT NOT NULL UNIQUE
);

CREATE TABLE teams (
    id BIGSERIAL PRIMARY KEY,
    game_id BIGINT NOT NULL REFERENCES games(id) ON DELETE RESTRICT,
    name TEXT NOT NULL,
    description TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (game_id, name)
);

CREATE TABLE players (
    id BIGSERIAL PRIMARY KEY,
    full_name TEXT NOT NULL,
    nickname TEXT NOT NULL UNIQUE,
    rating TEXT,
    photo_url TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE team_memberships (
    id BIGSERIAL PRIMARY KEY,
    team_id BIGINT NOT NULL REFERENCES teams(id) ON DELETE CASCADE,
    player_id BIGINT NOT NULL REFERENCES players(id) ON DELETE CASCADE,
    role TEXT,
    joined_at DATE,
    UNIQUE (team_id, player_id)
);

CREATE TABLE matches (
    id BIGSERIAL PRIMARY KEY,
    legacy_id BIGINT NOT NULL UNIQUE,
    team_id BIGINT NOT NULL REFERENCES teams(id) ON DELETE CASCADE,
    opponent TEXT NOT NULL,
    event_name TEXT NOT NULL,
    match_date TIMESTAMPTZ NOT NULL,
    status TEXT NOT NULL,
    score TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE news_articles (
    id BIGSERIAL PRIMARY KEY,
    legacy_id BIGINT NOT NULL UNIQUE,
    game_id BIGINT REFERENCES games(id) ON DELETE SET NULL,
    title TEXT NOT NULL,
    summary TEXT NOT NULL,
    body TEXT NOT NULL,
    image_url TEXT,
    featured BOOLEAN NOT NULL DEFAULT FALSE,
    published_at DATE NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE history_events (
    id BIGSERIAL PRIMARY KEY,
    title TEXT NOT NULL,
    description TEXT NOT NULL,
    event_year INTEGER NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- +goose Down
DROP TABLE history_events;
DROP TABLE news_articles;
DROP TABLE matches;
DROP TABLE team_memberships;
DROP TABLE players;
DROP TABLE teams;
DROP TABLE games;
