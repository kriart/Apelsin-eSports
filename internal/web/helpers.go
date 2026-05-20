package web

import (
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"time"
	"unicode"

	"apelsin-esports/internal/domain"
	"apelsin-esports/internal/users"
)

func newsCardModel(article domain.NewsArticle, authenticated bool) map[string]any {
	return map[string]any{
		"ID":      article.ID,
		"Title":   article.Title,
		"Date":    article.Date,
		"Game":    article.Game,
		"Content": article.Content,
		"URL":     newsURL(article.ID, authenticated),
	}
}

func formatGame(game string) string {
	switch game {
	case "cs2":
		return "CS2"
	case "dota2":
		return "Dota 2"
	case "rl":
		return "Rocket League"
	default:
		return prettifySlug(game)
	}
}

func truncate(text string, limit int) string {
	runes := []rune(strings.TrimSpace(text))
	if len(runes) <= limit {
		return string(runes)
	}
	return string(runes[:limit-1]) + "…"
}

func paragraphs(body string) []string {
	raw := strings.TrimSpace(body)
	if raw == "" {
		return nil
	}

	parts := strings.Split(raw, "\n\n")
	var items []string
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part != "" {
			items = append(items, part)
		}
	}
	return items
}

func formatValue(value any) string {
	switch typed := value.(type) {
	case nil:
		return "-"
	case json.Number:
		return typed.String()
	case float64:
		return strconv.FormatFloat(typed, 'f', -1, 64)
	case string:
		if strings.TrimSpace(typed) == "" {
			return "-"
		}
		return typed
	default:
		return fmt.Sprint(typed)
	}
}

func socialLabel(key string) string {
	switch key {
	case "vk":
		return "VK"
	case "twitch":
		return "Twitch"
	case "youtube":
		return "YouTube"
	case "telegram":
		return "Telegram"
	case "steam":
		return "Steam"
	default:
		return key
	}
}

func matchDate(value string) string {
	return strings.ReplaceAll(value, " ", " · ")
}

func commentDate(value string) string {
	parsed, err := time.Parse(time.RFC3339, strings.TrimSpace(value))
	if err != nil {
		return value
	}
	return parsed.Local().Format("02.01.2006 15:04")
}

func articleImage(name string) string {
	if strings.TrimSpace(name) == "" {
		return "/img/news_placeholder.svg"
	}
	if isExternalAsset(name) || strings.HasPrefix(strings.TrimSpace(name), "/uploads/") {
		return strings.TrimSpace(name)
	}
	return "/img/" + name
}

func playerPhoto(name string) string {
	if strings.TrimSpace(name) == "" {
		return "/img/player_placeholder.svg"
	}
	if isExternalAsset(name) || strings.HasPrefix(strings.TrimSpace(name), "/uploads/") {
		return strings.TrimSpace(name)
	}
	return "/img/" + name
}

func timelineClass(index int) string {
	if index%2 == 0 {
		return "timeline__event timeline__event--left"
	}
	return "timeline__event timeline__event--right"
}

func selectedGameText(game string) string {
	if game == "all" {
		return "Все"
	}
	return formatGame(game)
}

func contactTopics() []string {
	return []string{
		"Общие вопросы",
		"Состав/оргвопросы",
		"Спонсорство",
		"СМИ/пресса",
		"Другое",
	}
}

func itoa(value int) string {
	return strconv.Itoa(value)
}

func prettifySlug(value string) string {
	value = strings.TrimSpace(strings.ReplaceAll(value, "-", " "))
	if value == "" {
		return ""
	}
	parts := strings.Fields(value)
	for i, part := range parts {
		runes := []rune(strings.ToLower(part))
		if len(runes) == 0 {
			continue
		}
		runes[0] = unicode.ToUpper(runes[0])
		parts[i] = string(runes)
	}
	return strings.Join(parts, " ")
}

func isExternalAsset(value string) bool {
	parsed, err := url.Parse(strings.TrimSpace(value))
	return err == nil && parsed.Scheme != "" && parsed.Host != ""
}

func isAdmin(session domain.SessionState) bool {
	return session.Authenticated && session.Role == users.RoleAdmin
}
