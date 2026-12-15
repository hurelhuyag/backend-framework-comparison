package responses

import "app/models"

type Content struct {
	ID         int64     `json:"id"`
	CategoryID *int64    `json:"category_id"`
	Content    string    `json:"content"`
	Category   *Category `json:"category"`
}

type ContentPage struct {
	Page     int       `json:"page"`
	Size     int       `json:"size"`
	Contents []Content `json:"contents"`
}

func NewContent(content *models.Content) Content {
	return Content{
		ID:         content.ID,
		CategoryID: content.CategoryID,
		Content:    content.Content,
		Category:   NewCategory(content.Category),
	}
}

func NewContentPage(page, size int, contents []models.Content) ContentPage {
	out := make([]Content, len(contents))
	for i := range contents {
		out[i] = NewContent(&contents[i])
	}

	return ContentPage{Page: page, Size: size, Contents: out}
}
