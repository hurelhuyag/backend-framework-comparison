package contents

import (
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
)

type listContents struct {
	Page int `json:"page"`
	Size int `json:"size"`
}

// listQuery reads the list's query string. By default Laravel replaces an invalid query parameter
// with its default; requiring the ones the client sent makes them fail with a 400 instead.
func listQuery(r *web.Request) (listContents, error) {
	sent := r.URL.Query()
	query := listContents{Page: 1, Size: 20}
	err := r.QueryInto(&query,
		rule.Field(&query.Page, rule.When(sent.Has("page"), rule.Required), rule.Min(1), rule.Max(1_000_000)),
		rule.Field(&query.Size, rule.When(sent.Has("size"), rule.Required), rule.Min(1), rule.Max(100)),
	)

	return query, err
}

type updateContent struct {
	Content string `json:"content"`
}

func (f *updateContent) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Content, rule.Required, rule.Max(1000)),
	)
}
