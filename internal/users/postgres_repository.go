package users

import (
	"context"
	"database/sql"
	"strings"

	"apelsin-esports/internal/apperrors"
	"apelsin-esports/internal/domain"

	"github.com/uptrace/bun"
)

type PostgresRepository struct {
	db *bun.DB
}

type appUserRecord struct {
	bun.BaseModel  `bun:"table:app_users"`
	ID             int    `bun:"id,pk,autoincrement"`
	ProviderUserID string `bun:"provider_user_id"`
	Email          string `bun:"email"`
	DisplayName    string `bun:"display_name"`
	Role           string `bun:"role"`
}

func NewPostgresRepository(db *bun.DB) *PostgresRepository {
	return &PostgresRepository{db: db}
}

func (r *PostgresRepository) GetByProviderUserID(ctx context.Context, providerUserID string) (domain.AppUser, error) {
	var row struct {
		ID             int    `bun:"id"`
		ProviderUserID string `bun:"provider_user_id"`
		Email          string `bun:"email"`
		DisplayName    string `bun:"display_name"`
		Role           string `bun:"role"`
	}
	err := r.db.NewSelect().
		Table("app_users").
		Column("id", "provider_user_id", "email", "display_name", "role").
		Where("provider_user_id = ?", providerUserID).
		Limit(1).
		Scan(ctx, &row)
	if err != nil {
		if err == sql.ErrNoRows {
			return domain.AppUser{}, &apperrors.NotFoundError{Resource: "app user"}
		}
		return domain.AppUser{}, err
	}
	return mapAppUser(row.ID, row.ProviderUserID, row.Email, row.DisplayName, row.Role), nil
}

func (r *PostgresRepository) GetByEmail(ctx context.Context, email string) (domain.AppUser, error) {
	var row struct {
		ID             int    `bun:"id"`
		ProviderUserID string `bun:"provider_user_id"`
		Email          string `bun:"email"`
		DisplayName    string `bun:"display_name"`
		Role           string `bun:"role"`
	}
	err := r.db.NewSelect().
		Table("app_users").
		Column("id", "provider_user_id", "email", "display_name", "role").
		Where("LOWER(email) = LOWER(?)", email).
		Limit(1).
		Scan(ctx, &row)
	if err != nil {
		if err == sql.ErrNoRows {
			return domain.AppUser{}, &apperrors.NotFoundError{Resource: "app user"}
		}
		return domain.AppUser{}, err
	}
	return mapAppUser(row.ID, row.ProviderUserID, row.Email, row.DisplayName, row.Role), nil
}

func (r *PostgresRepository) Create(ctx context.Context, input CreateInput) (domain.AppUser, error) {
	record := &appUserRecord{
		ProviderUserID: input.ProviderUserID,
		Email:          input.Email,
		DisplayName:    input.DisplayName,
		Role:           input.Role,
	}
	if _, err := r.db.NewInsert().
		Model(record).
		Returning("id").
		Exec(ctx); err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "unique") {
			return domain.AppUser{}, &apperrors.ConflictError{Message: "Пользователь уже существует."}
		}
		return domain.AppUser{}, err
	}
	return r.GetByID(ctx, record.ID)
}

func (r *PostgresRepository) UpdateRole(ctx context.Context, id int, role string) (domain.AppUser, error) {
	result, err := r.db.NewUpdate().
		Table("app_users").
		Set("role = ?", role).
		Set("updated_at = NOW()").
		Where("id = ?", id).
		Exec(ctx)
	if err != nil {
		return domain.AppUser{}, err
	}
	affected, _ := result.RowsAffected()
	if affected == 0 {
		return domain.AppUser{}, &apperrors.NotFoundError{Resource: "app user"}
	}
	return r.GetByID(ctx, id)
}

func (r *PostgresRepository) HasAnyAdmin(ctx context.Context) (bool, error) {
	count, err := r.db.NewSelect().
		Table("app_users").
		Where("role = ?", RoleAdmin).
		Count(ctx)
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

func (r *PostgresRepository) GetByID(ctx context.Context, id int) (domain.AppUser, error) {
	var row struct {
		ID             int    `bun:"id"`
		ProviderUserID string `bun:"provider_user_id"`
		Email          string `bun:"email"`
		DisplayName    string `bun:"display_name"`
		Role           string `bun:"role"`
	}
	err := r.db.NewSelect().
		Table("app_users").
		Column("id", "provider_user_id", "email", "display_name", "role").
		Where("id = ?", id).
		Limit(1).
		Scan(ctx, &row)
	if err != nil {
		if err == sql.ErrNoRows {
			return domain.AppUser{}, &apperrors.NotFoundError{Resource: "app user"}
		}
		return domain.AppUser{}, err
	}
	return mapAppUser(row.ID, row.ProviderUserID, row.Email, row.DisplayName, row.Role), nil
}

func mapAppUser(id int, providerUserID string, email string, displayName string, role string) domain.AppUser {
	return domain.AppUser{
		ID:             id,
		ProviderUserID: providerUserID,
		Email:          email,
		DisplayName:    displayName,
		Role:           role,
	}
}
