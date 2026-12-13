package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/answers"
	"app/handlers/answervotes"
	"app/handlers/questions"
	"app/handlers/sessions"
	"app/handlers/sociallogin"
	"app/handlers/tags"
	"app/handlers/users"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Middleware(auth.RedirectIfAuthenticated{}).Group(func(route *routing.Router) {
		route.Get("/login", sessions.Create).Name("login")
		route.Get("/auth/github/redirect", sociallogin.Redirect).Name("auth.github")
		route.Get("/auth/github/callback", sociallogin.Callback)
	})

	route.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Get("/", questions.Index).Name("home")
		route.Post("/logout", sessions.Destroy).Name("logout")

		route.Get("/questions/create", questions.Create).Name("questions.create")
		route.Post("/questions", questions.Store).Name("questions.store")
		route.Get("/questions/{question}", questions.Show).Name("questions.show")
		route.Get("/questions/{question}/edit", questions.Edit).Name("questions.edit")
		route.Put("/questions/{question}", questions.Update).Name("questions.update")
		route.Delete("/questions/{question}", questions.Destroy).Name("questions.destroy")

		route.Post("/questions/{question}/answers", answers.Store).Name("answers.store")
		route.Get("/answers/{answer}/edit", answers.Edit).Name("answers.edit")
		route.Put("/answers/{answer}", answers.Update).Name("answers.update")
		route.Delete("/answers/{answer}", answers.Destroy).Name("answers.destroy")
		route.Post("/answers/{answer}/votes", answervotes.Store).Name("answers.votes.store")

		route.Get("/tags/{tag:name}", tags.Show).Name("tags.show")
		route.Get("/users/{user}", users.Show).Name("users.show")
	})

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
