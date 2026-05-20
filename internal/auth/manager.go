package auth

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strings"

	"apelsin-esports/internal/domain"
	"apelsin-esports/internal/users"

	"github.com/supertokens/supertokens-golang/recipe/emailpassword"
	"github.com/supertokens/supertokens-golang/recipe/session"
	"github.com/supertokens/supertokens-golang/recipe/session/sessmodels"
	"github.com/supertokens/supertokens-golang/supertokens"
)

var (
	errInvalidCredentials = errors.New("invalid credentials")
	errEmailExists        = errors.New("email already exists")
)

type Manager struct {
	config Config
	users  *users.Service
}

func New(config Config, userService *users.Service) (*Manager, error) {
	if userService == nil {
		return nil, errors.New("users service is required")
	}

	apiBasePath := config.APIBasePath
	websiteBasePath := config.WebsiteBasePath
	cookieSameSite := "lax"

	if err := supertokens.Init(supertokens.TypeInput{
		Supertokens: &supertokens.ConnectionInfo{
			ConnectionURI: config.ConnectionURI,
			APIKey:        config.APIKey,
		},
		AppInfo: supertokens.AppInfo{
			AppName:         config.AppName,
			APIDomain:       config.APIDomain,
			WebsiteDomain:   config.WebsiteDomain,
			APIBasePath:     &apiBasePath,
			WebsiteBasePath: &websiteBasePath,
		},
		RecipeList: []supertokens.Recipe{
			emailpassword.Init(nil),
			session.Init(&sessmodels.TypeInput{
				CookieSecure: &config.CookieSecure,
				CookieSameSite: &cookieSameSite,
				GetTokenTransferMethod: func(req *http.Request, forCreateNewSession bool, userContext supertokens.UserContext) sessmodels.TokenTransferMethod {
					return sessmodels.CookieTransferMethod
				},
			}),
		},
	}); err != nil {
		return nil, err
	}

	return &Manager{
		config: config,
		users:  userService,
	}, nil
}

func (m *Manager) Middleware(next http.Handler) http.Handler {
	return supertokens.Middleware(next)
}

func (m *Manager) AttachSession(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		state, err := m.OptionalSession(r, w)
		if err == nil && state.Authenticated {
			r = r.WithContext(withSessionState(r.Context(), state))
		}
		next.ServeHTTP(w, r)
	})
}

func (m *Manager) SignUp(ctx context.Context, req *http.Request, res http.ResponseWriter, email string, password string) (domain.AppUser, error) {
	response, err := emailpassword.SignUp("public", strings.ToLower(strings.TrimSpace(email)), password)
	if err != nil {
		return domain.AppUser{}, err
	}
	if response.EmailAlreadyExistsError != nil {
		return domain.AppUser{}, errEmailExists
	}
	if response.OK == nil {
		return domain.AppUser{}, errInvalidCredentials
	}

	appUser, err := m.users.EnsureForIdentity(ctx, response.OK.User.ID, response.OK.User.Email)
	if err != nil {
		return domain.AppUser{}, err
	}

	if _, err := session.CreateNewSession(req, res, "public", response.OK.User.ID, nil, nil); err != nil {
		return domain.AppUser{}, err
	}
	return appUser, nil
}

func (m *Manager) SignIn(ctx context.Context, req *http.Request, res http.ResponseWriter, email string, password string) (domain.AppUser, error) {
	response, err := emailpassword.SignIn("public", strings.ToLower(strings.TrimSpace(email)), password)
	if err != nil {
		return domain.AppUser{}, err
	}
	if response.WrongCredentialsError != nil {
		return domain.AppUser{}, errInvalidCredentials
	}
	if response.OK == nil {
		return domain.AppUser{}, errInvalidCredentials
	}

	appUser, err := m.users.EnsureForIdentity(ctx, response.OK.User.ID, response.OK.User.Email)
	if err != nil {
		return domain.AppUser{}, err
	}

	if _, err := session.CreateNewSession(req, res, "public", response.OK.User.ID, nil, nil); err != nil {
		return domain.AppUser{}, err
	}
	return appUser, nil
}

func (m *Manager) OptionalSession(req *http.Request, res http.ResponseWriter) (domain.SessionState, error) {
	sessionRequired := false
	stSession, err := session.GetSession(req, res, &sessmodels.VerifySessionOptions{
		SessionRequired: &sessionRequired,
	})
	if err != nil || stSession == nil {
		return domain.SessionState{}, err
	}

	appUser, err := m.users.GetByProviderUserID(req.Context(), stSession.GetUserID())
	if err != nil {
		if providerUser, lookupErr := emailpassword.GetUserByID(stSession.GetUserID()); lookupErr == nil && providerUser != nil {
			appUser, err = m.users.EnsureForIdentity(req.Context(), providerUser.ID, providerUser.Email)
		}
		if err != nil {
			return domain.SessionState{}, err
		}
	}

	return domain.SessionState{
		Authenticated: true,
		UserName:      appUser.DisplayName,
		Email:         appUser.Email,
		Role:          appUser.Role,
	}, nil
}

func (m *Manager) Logout(req *http.Request, res http.ResponseWriter) error {
	sessionRequired := false
	stSession, err := session.GetSession(req, res, &sessmodels.VerifySessionOptions{
		SessionRequired: &sessionRequired,
	})
	if err != nil {
		return err
	}
	if stSession != nil {
		if err := stSession.RevokeSession(); err != nil {
			return err
		}
	}
	recipe, err := session.GetRecipeInstanceOrThrowError()
	if err != nil {
		return err
	}
	return session.ClearSessionFromAllTokenTransferMethods(recipe.Config, req, res, nil)
}

func (m *Manager) RequireAuthenticatedPage(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		state, ok := m.sessionStateOrRedirect(w, r)
		if !ok {
			return
		}
		next(w, r.WithContext(withSessionState(r.Context(), state)))
	}
}

func (m *Manager) RequireAdminPage(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		state, ok := m.sessionStateOrRedirect(w, r)
		if !ok {
			return
		}
		if state.Role != users.RoleAdmin {
			http.Redirect(w, r, "/", http.StatusSeeOther)
			return
		}
		next(w, r.WithContext(withSessionState(r.Context(), state)))
	}
}

func (m *Manager) RequireAuthenticatedAPI(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		state, err := m.OptionalSession(r, w)
		if err != nil || !state.Authenticated {
			w.Header().Set("Content-Type", "application/json; charset=utf-8")
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte("{\"error\":\"authentication required\"}\n"))
			return
		}
		next(w, r.WithContext(withSessionState(r.Context(), state)))
	}
}

func (m *Manager) RequireAdminAPI(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		state, err := m.OptionalSession(r, w)
		if err != nil || !state.Authenticated {
			w.Header().Set("Content-Type", "application/json; charset=utf-8")
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte("{\"error\":\"authentication required\"}\n"))
			return
		}
		if state.Role != users.RoleAdmin {
			w.Header().Set("Content-Type", "application/json; charset=utf-8")
			w.WriteHeader(http.StatusForbidden)
			_, _ = w.Write([]byte("{\"error\":\"forbidden\"}\n"))
			return
		}
		next(w, r.WithContext(withSessionState(r.Context(), state)))
	}
}

func (m *Manager) LoginURL(current string) string {
	return buildAuthRedirectURL("/login", current)
}

func (m *Manager) SignupURL(current string) string {
	return buildAuthRedirectURL("/signup", current)
}

func (m *Manager) LogoutURL(current string) string {
	return buildAuthRedirectURL("/logout", current)
}

func buildAuthRedirectURL(path string, current string) string {
	query := url.Values{}
	if strings.TrimSpace(current) != "" && current != path {
		query.Set("next", current)
	}
	if encoded := query.Encode(); encoded != "" {
		return path + "?" + encoded
	}
	return path
}

func (m *Manager) sessionStateOrRedirect(w http.ResponseWriter, r *http.Request) (domain.SessionState, bool) {
	state, err := m.OptionalSession(r, w)
	if err != nil || !state.Authenticated {
		http.Redirect(w, r, m.LoginURL(r.URL.RequestURI()), http.StatusSeeOther)
		return domain.SessionState{}, false
	}
	return state, true
}

func IsInvalidCredentials(err error) bool {
	return errors.Is(err, errInvalidCredentials)
}

func IsEmailExists(err error) bool {
	return errors.Is(err, errEmailExists)
}
