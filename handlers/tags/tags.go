package tags

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/handlers/questions"
	"app/models"
)

func Show(r *web.Request) *web.Response {
	tag, err := model.FromRoute[models.Tag](r, "tag")
	if err != nil {
		return web.Fail(err)
	}

	tagged, err := questions.Listing().
		WhereRelationEq("tags", "tags.id", tag.ID).
		Paginate(r, r.Page(15))
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Questions/Index", inertia.Props{"questions": tagged, "tag": tag.Name})
}
