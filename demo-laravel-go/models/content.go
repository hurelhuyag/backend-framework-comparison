package models

// CategoryChain eager-loads a content's category up to the root. Categories are at most 3 levels
// deep, and each level is one batched query.
const CategoryChain = "category.parent.parent"

type Content struct {
	ID         int64
	CategoryID *int64
	Content    string

	Category *Category `model:"belongs_to"`
}

func (Content) TableName() string { return "content" }
