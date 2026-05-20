package users

import (
	"context"
	"strings"

	"apelsin-esports/internal/apperrors"
	"apelsin-esports/internal/domain"
)

const (
	RoleUser  = "user"
	RoleAdmin = "admin"
)

type Repository interface {
	GetByProviderUserID(context.Context, string) (domain.AppUser, error)
	GetByEmail(context.Context, string) (domain.AppUser, error)
	Create(context.Context, CreateInput) (domain.AppUser, error)
	UpdateRole(context.Context, int, string) (domain.AppUser, error)
	HasAnyAdmin(context.Context) (bool, error)
}

type CreateInput struct {
	ProviderUserID string
	Email          string
	DisplayName    string
	Role           string
}

type Service struct {
	repo        Repository
	defaultRole string
	adminEmail  string
}

func NewService(repo Repository, defaultRole string, adminEmail string) *Service {
	defaultRole = normalizeRole(defaultRole)
	if defaultRole == "" {
		defaultRole = RoleUser
	}
	return &Service{
		repo:        repo,
		defaultRole: defaultRole,
		adminEmail:  strings.ToLower(strings.TrimSpace(adminEmail)),
	}
}

func (s *Service) GetByProviderUserID(ctx context.Context, providerUserID string) (domain.AppUser, error) {
	providerUserID = strings.TrimSpace(providerUserID)
	if providerUserID == "" {
		return domain.AppUser{}, &apperrors.NotFoundError{Resource: "app user"}
	}
	return s.repo.GetByProviderUserID(ctx, providerUserID)
}

func (s *Service) EnsureForIdentity(ctx context.Context, providerUserID string, email string) (domain.AppUser, error) {
	providerUserID = strings.TrimSpace(providerUserID)
	email = strings.ToLower(strings.TrimSpace(email))
	if providerUserID == "" || email == "" {
		return domain.AppUser{}, &apperrors.ValidationError{
			Message: "Некорректные данные пользователя.",
			Fields: map[string]string{
				"providerUserID": "Provider user ID обязателен.",
				"email":          "Email обязателен.",
			},
		}
	}

	if existing, err := s.repo.GetByProviderUserID(ctx, providerUserID); err == nil {
		return s.ensureAdminRole(ctx, existing)
	}

	displayName := displayNameFromEmail(email)
	role := s.defaultRole
	hasAdmin, err := s.repo.HasAnyAdmin(ctx)
	if err != nil {
		return domain.AppUser{}, err
	}
	if (email == s.adminEmail && s.adminEmail != "") || !hasAdmin {
		role = RoleAdmin
	}

	created, err := s.repo.Create(ctx, CreateInput{
		ProviderUserID: providerUserID,
		Email:          email,
		DisplayName:    displayName,
		Role:           role,
	})
	if err != nil {
		if existing, lookupErr := s.repo.GetByEmail(ctx, email); lookupErr == nil {
			return s.ensureAdminRole(ctx, existing)
		}
		return domain.AppUser{}, err
	}

	return created, nil
}

func (s *Service) ensureAdminRole(ctx context.Context, user domain.AppUser) (domain.AppUser, error) {
	shouldElevate := !strings.EqualFold(user.Role, RoleAdmin) &&
		((s.adminEmail != "" && strings.EqualFold(user.Email, s.adminEmail)) || user.Role == "")
	if !shouldElevate {
		return user, nil
	}
	return s.repo.UpdateRole(ctx, user.ID, RoleAdmin)
}

func normalizeRole(value string) string {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case RoleAdmin:
		return RoleAdmin
	case RoleUser:
		return RoleUser
	default:
		return ""
	}
}

func displayNameFromEmail(email string) string {
	local := email
	if at := strings.Index(local, "@"); at >= 0 {
		local = local[:at]
	}
	local = strings.TrimSpace(local)
	if local == "" {
		return "User"
	}

	parts := strings.Fields(strings.NewReplacer(".", " ", "_", " ", "-", " ").Replace(local))
	for i, part := range parts {
		if part == "" {
			continue
		}
		parts[i] = strings.ToUpper(part[:1]) + strings.ToLower(part[1:])
	}
	return strings.Join(parts, " ")
}
