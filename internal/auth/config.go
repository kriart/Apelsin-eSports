package auth

import (
	"fmt"
	"os"
	"strings"
)

type Config struct {
	ConnectionURI    string
	APIKey           string
	AppName          string
	APIDomain        string
	WebsiteDomain    string
	APIBasePath      string
	WebsiteBasePath  string
	DefaultRole      string
	AdminEmail       string
	CookieSecure     bool
}

func ConfigFromEnv() (Config, error) {
	cfg := Config{
		ConnectionURI:   strings.TrimSpace(os.Getenv("SUPERTOKENS_CONNECTION_URI")),
		APIKey:          strings.TrimSpace(os.Getenv("SUPERTOKENS_API_KEY")),
		AppName:         strings.TrimSpace(os.Getenv("APP_NAME")),
		APIDomain:       strings.TrimSpace(os.Getenv("API_DOMAIN")),
		WebsiteDomain:   strings.TrimSpace(os.Getenv("WEBSITE_DOMAIN")),
		APIBasePath:     defaultString(os.Getenv("SUPERTOKENS_API_BASE_PATH"), "/auth"),
		WebsiteBasePath: defaultString(os.Getenv("SUPERTOKENS_WEBSITE_BASE_PATH"), "/auth"),
		DefaultRole:     defaultString(os.Getenv("AUTH_DEFAULT_ROLE"), "user"),
		AdminEmail:      strings.ToLower(strings.TrimSpace(os.Getenv("AUTH_ADMIN_EMAIL"))),
		CookieSecure:    parseBoolDefault(os.Getenv("SESSION_COOKIE_SECURE"), strings.HasPrefix(strings.TrimSpace(os.Getenv("API_DOMAIN")), "https://")),
	}
	if cfg.AppName == "" {
		cfg.AppName = "Apelsin eSports"
	}
	if cfg.ConnectionURI == "" {
		return Config{}, fmt.Errorf("SUPERTOKENS_CONNECTION_URI is required")
	}
	if cfg.APIKey == "" {
		return Config{}, fmt.Errorf("SUPERTOKENS_API_KEY is required")
	}
	if cfg.APIDomain == "" {
		return Config{}, fmt.Errorf("API_DOMAIN is required")
	}
	if cfg.WebsiteDomain == "" {
		cfg.WebsiteDomain = cfg.APIDomain
	}
	return cfg, nil
}

func defaultString(value string, fallback string) string {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		return fallback
	}
	return trimmed
}

func parseBoolDefault(value string, fallback bool) bool {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "1", "true", "yes", "on":
		return true
	case "0", "false", "no", "off":
		return false
	default:
		return fallback
	}
}
