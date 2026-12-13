package sociallogin

import (
	"cmp"
	"context"
	"database/sql"
	"errors"

	"go.laravel.com/auth"
	"go.laravel.com/auth/social"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

func Redirect(r *web.Request) *web.Response {
	return social.Redirect(r, social.GitHub)
}

func Callback(r *web.Request) *web.Response {
	profile, err := social.User(r, social.GitHub)
	if errors.Is(err, social.ErrDenied) {
		inertia.Flash(r, "error", "GitHub sign in was cancelled.")

		return web.Redirect("/login")
	}
	if err != nil {
		return web.Fail(err)
	}

	user, err := findOrCreateUser(r, profile)
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Login(r, user, true); err != nil {
		return web.Fail(err)
	}

	return auth.RedirectIntended("/")
}

func findOrCreateUser(ctx context.Context, profile *social.Profile) (*models.User, error) {
	user, err := model.Query[models.User]().WhereEq("github_id", profile.ID).First(ctx)
	if errors.Is(err, sql.ErrNoRows) {
		user = models.User{
			GithubID: profile.ID,
			Name:     cmp.Or(profile.Name, profile.Nickname),
			Nickname: profile.Nickname,
			Email:    optional(profile.Email),
			Avatar:   optional(profile.Avatar),
		}

		return &user, model.Create(ctx, &user)
	}
	if err != nil {
		return nil, err
	}

	err = model.Update(ctx, &user, db.Values{
		"nickname": profile.Nickname,
		"avatar":   optional(profile.Avatar),
	})

	return &user, err
}

func optional(value string) *string {
	if value == "" {
		return nil
	}

	return &value
}
