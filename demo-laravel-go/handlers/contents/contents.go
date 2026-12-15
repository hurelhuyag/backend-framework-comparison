package contents

import (
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/responses"
)

func Index(r *web.Request) *web.Response {
	query, err := listQuery(r)
	if err != nil {
		return web.Fail(err)
	}

	contents, err := model.Query[models.Content]().
		With(models.CategoryChain).
		OrderBy("id").
		ForPage(query.Page, query.Size).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(responses.NewContentPage(query.Page, query.Size, contents))
}

func Show(r *web.Request) *web.Response {
	content, err := model.Query[models.Content]().With(models.CategoryChain).FromRoute(r, "content")
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(responses.NewContent(&content))
}

func Update(r *web.Request) *web.Response {
	content, err := model.Query[models.Content]().FromRoute(r, "content")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[updateContent]()
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Update(r, &content, db.Values{"content": form.Content}); err != nil {
		return web.Fail(err)
	}

	// The category chain is loaded only once the update has succeeded.
	if err := model.Load(r, &content, models.CategoryChain); err != nil {
		return web.Fail(err)
	}

	return web.JSON(responses.NewContent(&content))
}
