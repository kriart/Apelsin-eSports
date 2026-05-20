-- +goose Up
CREATE TABLE match_teams (
    id BIGSERIAL PRIMARY KEY,
    match_id BIGINT NOT NULL REFERENCES matches(id) ON DELETE CASCADE,
    name TEXT NOT NULL,
    sort_order INTEGER NOT NULL,
    UNIQUE (match_id, sort_order)
);

CREATE TABLE match_player_stats (
    id BIGSERIAL PRIMARY KEY,
    match_team_id BIGINT NOT NULL REFERENCES match_teams(id) ON DELETE CASCADE,
    player_id BIGINT REFERENCES players(id) ON DELETE SET NULL,
    nickname TEXT NOT NULL,
    kills TEXT,
    deaths TEXT,
    assists TEXT,
    sort_order INTEGER NOT NULL,
    UNIQUE (match_team_id, sort_order)
);

-- +goose Down
DROP TABLE match_player_stats;
DROP TABLE match_teams;
