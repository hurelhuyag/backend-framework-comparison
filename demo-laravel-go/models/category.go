package models

type Category struct {
	ID       int64
	ParentID *int64
	Name     string

	Parent *Category `model:"belongs_to"`
}

func (Category) TableName() string { return "category" }
