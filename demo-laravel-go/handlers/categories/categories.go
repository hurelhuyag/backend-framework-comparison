package categories

import (
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/responses"
)

func Index(r *web.Request) *web.Response {
	categories, err := model.Query[models.Category]().With("parent.parent").OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(responses.NewCategories(categories))
}
