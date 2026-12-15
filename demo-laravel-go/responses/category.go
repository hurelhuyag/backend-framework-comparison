// Package responses holds the JSON shapes the API returns, mapped from models.
package responses

import "app/models"

type Category struct {
	ID       int64     `json:"id"`
	ParentID *int64    `json:"parent_id"`
	Name     string    `json:"name"`
	Parent   *Category `json:"parent"`
}

func NewCategory(category *models.Category) *Category {
	if category == nil {
		return nil
	}

	return &Category{
		ID:       category.ID,
		ParentID: category.ParentID,
		Name:     category.Name,
		Parent:   NewCategory(category.Parent),
	}
}

func NewCategories(categories []models.Category) []*Category {
	out := make([]*Category, len(categories))
	for i := range categories {
		out[i] = NewCategory(&categories[i])
	}

	return out
}
