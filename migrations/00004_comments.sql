-- +goose Up
CREATE TABLE comments (
    id BIGSERIAL PRIMARY KEY,
    news_article_id BIGINT NOT NULL REFERENCES news_articles(id) ON DELETE CASCADE,
    author_name TEXT NOT NULL,
    body TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX comments_news_article_id_idx ON comments(news_article_id, created_at DESC, id DESC);

-- +goose Down
DROP TABLE comments;
