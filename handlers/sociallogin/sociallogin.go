package sociallogin

import (
	"cmp"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/url"
	"slices"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/auth/social"
	"go.laravel.com/db"
	"go.laravel.com/httpclient"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/services"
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

	if settings := services.From(r); settings.OnlyCompanyMembers {
		member, err := belongsTo(r, profile, settings.Company)
		if err != nil {
			return web.Fail(err)
		}
		if !member {
			inertia.Flash(r, "error", fmt.Sprintf("Only public members of the %s GitHub organization can sign in.", settings.Company))

			return web.Redirect("/login")
		}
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

type organization struct {
	Login string `json:"login"`
}

// belongsTo checks public memberships only: GitHub shares private ones solely
// with apps granted the read:org scope.
func belongsTo(ctx context.Context, profile *social.Profile, company string) (bool, error) {
	if company == "" {
		return false, nil
	}

	orgs, err := httpclient.Token(profile.Token.Access).
		GetJSON[[]organization](ctx, "https://api.github.com/users/"+url.PathEscape(profile.Nickname)+"/orgs")
	if err != nil {
		return false, fmt.Errorf("listing GitHub organizations: %w", err)
	}

	return slices.ContainsFunc(orgs, func(org organization) bool {
		return strings.EqualFold(org.Login, company)
	}), nil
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
