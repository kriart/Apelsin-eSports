-- +goose Up
CREATE TABLE player_social_links (
    id BIGSERIAL PRIMARY KEY,
    player_id BIGINT NOT NULL REFERENCES players(id) ON DELETE CASCADE,
    platform TEXT NOT NULL,
    url TEXT NOT NULL,
    UNIQUE (player_id, platform)
);

-- +goose Down
DROP TABLE player_social_links;
