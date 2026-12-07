package identity

import (
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/inertia"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
)

type credentials struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (f *credentials) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Email, rule.Required, rule.Email),
		rule.Field(&f.Password, rule.Required))
}

func RegisterRoutes(router *routing.Router) {
	router.Get("/login", LoginPage).Name("login")
	router.Post("/login", Login).Middleware(middleware.ThrottlePerMinute(12))
}

func LoginPage(r *web.Request) *web.Response {
	if auth.Check(r) {
		return web.Redirect("/approvals")
	}
	return inertia.Render("Login", inertia.Props{"demo": config.From(r).App.Env == "local"})
}

func Login(r *web.Request) *web.Response {
	form, err := r.Validate[credentials]()
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Attempt(r, strings.ToLower(form.Email), form.Password, false); err != nil {
		return web.Fail(err)
	}
	return auth.RedirectIntended("/approvals")
}

func Logout(r *web.Request) *web.Response {
	if err := auth.Logout(r); err != nil {
		return web.Fail(err)
	}
	inertia.ClearHistory(r)
	return web.Redirect("/login")
}
