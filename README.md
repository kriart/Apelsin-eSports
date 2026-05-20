# Апельсин eSports

Веб-приложение киберспортивной команды с новостями, комментариями, составами, историей и контактами.

Автор: Артем Киш

## Доменная область

Проект моделирует деятельность киберспортивной организации: игровые дисциплины, составы по играм, игроков, участие игроков в составах, матчи, новости, комментарии к новостям и исторические события клуба.

Выделенные сущности:

- `games`
- `teams`
- `players`
- `player_social_links`
- `team_memberships`
- `matches`
- `match_teams`
- `match_player_stats`
- `news_articles`
- `comments`
- `history_events`

ER-диаграмма: [ERD.md](ERD.md)

## Архитектура ЛР3

Проект разделён на поддомены:

- `news` — бизнес-логика и хранилища новостей
- `comments` — бизнес-логика комментариев и SSE-уведомления
- `web` — MVC-страницы, HTML-рендеринг, общие страницы сайта и API-обвязка
- `storage/postgresstore` — инициализация PostgreSQL, миграции и сидирование

CRUD в MVC реализован для новостей и комментариев.
SSE реализован для комментариев на странице новости.

## REST API ЛР4

- OpenAPI: `/api/openapi.yaml`
- Swagger UI: `/api/docs`

Поддерживаемые REST-модули:

- `GET/POST/PATCH/DELETE /api/news`
- `GET/POST/PATCH/DELETE /api/news/{id}/comments`

Списки поддерживают пагинацию через параметры `page` и `per_page`, а ссылки на соседние страницы передаются в заголовке `Link`.

## Render

- Build Command: `go build -buildvcs=false -o app ./cmd/app`
- Start Command: `./app`
- Environment: `DATABASE_URL=<internal postgres url>`

- Render URL: `https://apelsin-esports.onrender.com/`
