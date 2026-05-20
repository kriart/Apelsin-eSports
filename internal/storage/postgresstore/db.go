package postgresstore

import (
	"context"
	"database/sql"
	"fmt"
	"net/url"
	"strings"
	"time"

	"apelsin-esports/internal/domain"

	"github.com/pressly/goose/v3"
	"github.com/uptrace/bun"
	"github.com/uptrace/bun/dialect/pgdialect"
	"github.com/uptrace/bun/driver/pgdriver"
)

const migrationsDir = "migrations"

type BootstrapResult struct {
	DB       *bun.DB
	SQLDB    *sql.DB
	SiteData domain.SiteData
}

func Bootstrap(dsn string, fallback domain.SiteData) (*BootstrapResult, error) {
	db, sqlDB, err := openDatabase(dsn)
	if err != nil {
		return nil, err
	}

	if err := runMigrations(sqlDB); err != nil {
		_ = sqlDB.Close()
		return nil, err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	if err := seedDatabaseIfNeeded(ctx, db, fallback); err != nil {
		_ = sqlDB.Close()
		return nil, err
	}

	data, err := loadSiteDataFromDatabase(ctx, db)
	if err != nil {
		_ = sqlDB.Close()
		return nil, err
	}

	return &BootstrapResult{
		DB:       db,
		SQLDB:    sqlDB,
		SiteData: data,
	}, nil
}

func Load(dsn string, fallback domain.SiteData) (domain.SiteData, func() error, error) {
	result, err := Bootstrap(dsn, fallback)
	if err != nil {
		return domain.SiteData{}, nil, err
	}

	closeFn := func() error {
		return result.SQLDB.Close()
	}

	return result.SiteData, closeFn, nil
}

func openDatabase(dsn string) (*bun.DB, *sql.DB, error) {
	connector := pgdriver.NewConnector(pgdriver.WithDSN(normalizeDatabaseURL(dsn)))
	sqlDB := sql.OpenDB(connector)
	sqlDB.SetMaxOpenConns(10)
	sqlDB.SetMaxIdleConns(5)
	sqlDB.SetConnMaxLifetime(30 * time.Minute)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := sqlDB.PingContext(ctx); err != nil {
		_ = sqlDB.Close()
		return nil, nil, fmt.Errorf("ping postgres: %w", err)
	}

	return bun.NewDB(sqlDB, pgdialect.New()), sqlDB, nil
}

func runMigrations(db *sql.DB) error {
	if err := goose.SetDialect("postgres"); err != nil {
		return fmt.Errorf("configure migrations: %w", err)
	}
	if err := goose.Up(db, migrationsDir); err != nil {
		return fmt.Errorf("run migrations: %w", err)
	}
	return nil
}

func normalizeDatabaseURL(dsn string) string {
	if strings.Contains(dsn, "sslmode=") {
		return dsn
	}

	parsed, err := url.Parse(dsn)
	if err != nil {
		return dsn
	}

	if strings.Contains(parsed.Hostname(), "render.com") {
		query := parsed.Query()
		query.Set("sslmode", "require")
		parsed.RawQuery = query.Encode()
		return parsed.String()
	}

	return dsn
}
