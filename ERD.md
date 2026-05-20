# ER Diagram

```mermaid
erDiagram
    GAMES ||--o{ TEAMS : has
    GAMES ||--o{ NEWS_ARTICLES : categorizes
    NEWS_ARTICLES ||--o{ COMMENTS : contains
    TEAMS ||--o{ TEAM_MEMBERSHIPS : includes
    PLAYERS ||--o{ TEAM_MEMBERSHIPS : joins
    PLAYERS ||--o{ PLAYER_SOCIAL_LINKS : links
    TEAMS ||--o{ MATCHES : plays
    MATCHES ||--o{ MATCH_TEAMS : contains
    MATCH_TEAMS ||--o{ MATCH_PLAYER_STATS : tracks
    PLAYERS o|--o{ MATCH_PLAYER_STATS : may_reference

    GAMES {
        bigint id PK
        text slug UK
        text name
    }

    TEAMS {
        bigint id PK
        bigint game_id FK
        text name
        text description
    }

    PLAYERS {
        bigint id PK
        text full_name
        text nickname UK
        text rating
        text photo_url
    }

    PLAYER_SOCIAL_LINKS {
        bigint id PK
        bigint player_id FK
        text platform
        text url
    }

    TEAM_MEMBERSHIPS {
        bigint id PK
        bigint team_id FK
        bigint player_id FK
        text role
        date joined_at
    }

    MATCHES {
        bigint id PK
        bigint legacy_id UK
        bigint team_id FK
        text opponent
        text event_name
        timestamptz match_date
        text status
        text score
    }

    MATCH_TEAMS {
        bigint id PK
        bigint match_id FK
        text name
        integer sort_order
    }

    MATCH_PLAYER_STATS {
        bigint id PK
        bigint match_team_id FK
        bigint player_id FK
        text nickname
        text kills
        text deaths
        text assists
        integer sort_order
    }

    NEWS_ARTICLES {
        bigint id PK
        bigint legacy_id UK
        bigint game_id FK
        text title
        text summary
        text body
        date published_at
        boolean featured
    }

    COMMENTS {
        bigint id PK
        bigint news_article_id FK
        text author_name
        text body
        timestamptz created_at
        timestamptz updated_at
    }

    HISTORY_EVENTS {
        bigint id PK
        text title
        text description
        integer event_year
    }
```
