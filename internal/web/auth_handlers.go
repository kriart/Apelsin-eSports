package web

import (
	"net/http"
	"net/url"
	"strings"

	"apelsin-esports/internal/auth"
)

func (s *Site) handleLoginForm(w http.ResponseWriter, r *http.Request) {
	if s.auth == nil {
		s.renderErrorPage(w, r, http.StatusServiceUnavailable, "Авторизация недоступна", "Auth provider не настроен.")
		return
	}
	session := sessionFromRequest(r)
	next := safeNextPath(r.URL.Query().Get("next"))
	if session.Authenticated {
		http.Redirect(w, r, next, http.StatusSeeOther)
		return
	}

	page := AuthPageData{
		BasePageData:   s.basePageData(r, session, "Вход", "auth"),
		FormTitle:      "Вход",
		SubmitLabel:    "Войти",
		Action:         "/login",
		AlternativeURL: buildCurrentURL("/signup", mapToValues("next", next)),
		AlternativeCTA: "Нет аккаунта? Регистрация",
		Next:           next,
	}
	s.renderPage(w, "auth_login", page)
}

func (s *Site) handleLoginSubmit(w http.ResponseWriter, r *http.Request) {
	if s.auth == nil {
		s.renderErrorPage(w, r, http.StatusServiceUnavailable, "Авторизация недоступна", "Auth provider не настроен.")
		return
	}
	if err := r.ParseForm(); err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	email := strings.TrimSpace(r.FormValue("email"))
	password := r.FormValue("password")
	next := safeNextPath(r.FormValue("next"))

	_, err := s.auth.SignIn(r.Context(), r, w, email, password)
	if err == nil {
		http.Redirect(w, r, next, http.StatusSeeOther)
		return
	}

	page := AuthPageData{
		BasePageData:   s.basePageData(r, sessionFromRequest(r), "Вход", "auth"),
		FormTitle:      "Вход",
		SubmitLabel:    "Войти",
		Action:         "/login",
		AlternativeURL: buildCurrentURL("/signup", mapToValues("next", next)),
		AlternativeCTA: "Нет аккаунта? Регистрация",
		Next:           next,
		Values:         AuthFormValues{Email: email},
		Error:          loginErrorMessage(err),
	}
	s.renderPage(w, "auth_login", page)
}

func (s *Site) handleSignupForm(w http.ResponseWriter, r *http.Request) {
	if s.auth == nil {
		s.renderErrorPage(w, r, http.StatusServiceUnavailable, "Авторизация недоступна", "Auth provider не настроен.")
		return
	}
	session := sessionFromRequest(r)
	next := safeNextPath(r.URL.Query().Get("next"))
	if session.Authenticated {
		http.Redirect(w, r, next, http.StatusSeeOther)
		return
	}

	page := AuthPageData{
		BasePageData:   s.basePageData(r, session, "Регистрация", "auth"),
		FormTitle:      "Регистрация",
		SubmitLabel:    "Создать аккаунт",
		Action:         "/signup",
		AlternativeURL: buildCurrentURL("/login", mapToValues("next", next)),
		AlternativeCTA: "Уже есть аккаунт? Войти",
		Next:           next,
	}
	s.renderPage(w, "auth_signup", page)
}

func (s *Site) handleSignupSubmit(w http.ResponseWriter, r *http.Request) {
	if s.auth == nil {
		s.renderErrorPage(w, r, http.StatusServiceUnavailable, "Авторизация недоступна", "Auth provider не настроен.")
		return
	}
	if err := r.ParseForm(); err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	email := strings.TrimSpace(r.FormValue("email"))
	password := r.FormValue("password")
	next := safeNextPath(r.FormValue("next"))

	_, err := s.auth.SignUp(r.Context(), r, w, email, password)
	if err == nil {
		http.Redirect(w, r, next, http.StatusSeeOther)
		return
	}

	page := AuthPageData{
		BasePageData:   s.basePageData(r, sessionFromRequest(r), "Регистрация", "auth"),
		FormTitle:      "Регистрация",
		SubmitLabel:    "Создать аккаунт",
		Action:         "/signup",
		AlternativeURL: buildCurrentURL("/login", mapToValues("next", next)),
		AlternativeCTA: "Уже есть аккаунт? Войти",
		Next:           next,
		Values:         AuthFormValues{Email: email},
		Error:          signupErrorMessage(err),
	}
	s.renderPage(w, "auth_signup", page)
}

func (s *Site) handleLogout(w http.ResponseWriter, r *http.Request) {
	if s.auth == nil {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}
	next := safeNextPath(r.URL.Query().Get("next"))
	_ = s.auth.Logout(r, w)
	http.Redirect(w, r, next, http.StatusSeeOther)
}

func loginErrorMessage(err error) string {
	switch {
	case auth.IsInvalidCredentials(err):
		return "Неверный email или пароль."
	default:
		return "Не удалось выполнить вход."
	}
}

func signupErrorMessage(err error) string {
	switch {
	case auth.IsEmailExists(err):
		return "Пользователь с таким email уже существует."
	default:
		return "Не удалось создать аккаунт."
	}
}

func mapToValues(key string, value string) url.Values {
	if strings.TrimSpace(value) == "" {
		return nil
	}
	return url.Values{key: {value}}
}
