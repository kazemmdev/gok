package category

import (
	"time"
)

// CategoryInput is the request body for creating and updating a category.
type CategoryInput struct {
	Name string `json:"name" validate:"required,max=255"`
}

// Fill copies the input onto a model.
func (in CategoryInput) Fill(m *Category) {
	m.Name = in.Name
}

// ListCategoriesQuery is the list endpoint's query string.
type ListCategoriesQuery struct {
	Page    int
	PerPage int
	Search  string
}

// CategoryResource is how a category looks in API responses.
type CategoryResource struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// NewCategoryResource maps a model to its API shape.
func NewCategoryResource(m *Category) CategoryResource {
	return CategoryResource{
		ID:        m.UUID,
		Name:      m.Name,
		CreatedAt: m.CreatedAt,
		UpdatedAt: m.UpdatedAt,
	}
}
