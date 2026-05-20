package users

import (
	"context"
	"sync"

	"apelsin-esports/internal/apperrors"
	"apelsin-esports/internal/domain"
)

type MemoryRepository struct {
	mu       sync.RWMutex
	nextID   int
	byID     map[int]domain.AppUser
	byEmail  map[string]int
	bySTUser map[string]int
}

func NewMemoryRepository() *MemoryRepository {
	return &MemoryRepository{
		nextID:   1,
		byID:     make(map[int]domain.AppUser),
		byEmail:  make(map[string]int),
		bySTUser: make(map[string]int),
	}
}

func (r *MemoryRepository) GetByProviderUserID(_ context.Context, providerUserID string) (domain.AppUser, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	id, ok := r.bySTUser[providerUserID]
	if !ok {
		return domain.AppUser{}, &apperrors.NotFoundError{Resource: "app user"}
	}
	return r.byID[id], nil
}

func (r *MemoryRepository) GetByEmail(_ context.Context, email string) (domain.AppUser, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	id, ok := r.byEmail[email]
	if !ok {
		return domain.AppUser{}, &apperrors.NotFoundError{Resource: "app user"}
	}
	return r.byID[id], nil
}

func (r *MemoryRepository) Create(_ context.Context, input CreateInput) (domain.AppUser, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, exists := r.bySTUser[input.ProviderUserID]; exists {
		return domain.AppUser{}, &apperrors.ConflictError{Message: "Пользователь уже существует."}
	}
	if _, exists := r.byEmail[input.Email]; exists {
		return domain.AppUser{}, &apperrors.ConflictError{Message: "Пользователь уже существует."}
	}
	item := domain.AppUser{
		ID:             r.nextID,
		ProviderUserID: input.ProviderUserID,
		Email:          input.Email,
		DisplayName:    input.DisplayName,
		Role:           input.Role,
	}
	r.nextID++
	r.byID[item.ID] = item
	r.bySTUser[item.ProviderUserID] = item.ID
	r.byEmail[item.Email] = item.ID
	return item, nil
}

func (r *MemoryRepository) UpdateRole(_ context.Context, id int, role string) (domain.AppUser, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	item, ok := r.byID[id]
	if !ok {
		return domain.AppUser{}, &apperrors.NotFoundError{Resource: "app user"}
	}
	item.Role = role
	r.byID[id] = item
	return item, nil
}

func (r *MemoryRepository) HasAnyAdmin(_ context.Context) (bool, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	for _, item := range r.byID {
		if item.Role == RoleAdmin {
			return true, nil
		}
	}
	return false, nil
}
