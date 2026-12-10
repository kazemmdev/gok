package post

import (
	"time"
)

// PostInput is the request body for creating and updating a post.
type PostInput struct {
	CategoryID  int64      `json:"category_id" validate:"required,gt=0"`
	Title       string     `json:"title" validate:"required,max=255"`
	Body        *string    `json:"body"`
	Status      *string    `json:"status" validate:"omitempty,max=20"`
	PublishedAt *time.Time `json:"published_at"`
}

// Fill copies the input onto a model.
func (in PostInput) Fill(m *Post) {
	m.CategoryID = in.CategoryID
	m.Title = in.Title
	m.Body = in.Body
	if in.Status != nil {
		m.Status = *in.Status
	}
	m.PublishedAt = in.PublishedAt
}

// ListPostsQuery is the list endpoint's query string.
type ListPostsQuery struct {
	Page    int
	PerPage int
	Search  string
}

// PostResource is how a post looks in API responses.
type PostResource struct {
	ID          string     `json:"id"`
	CategoryID  int64      `json:"category_id"`
	Title       string     `json:"title"`
	Body        *string    `json:"body"`
	Status      string     `json:"status"`
	PublishedAt *time.Time `json:"published_at"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

// NewPostResource maps a model to its API shape.
func NewPostResource(m *Post) PostResource {
	return PostResource{
		ID:          m.UUID,
		CategoryID:  m.CategoryID,
		Title:       m.Title,
		Body:        m.Body,
		Status:      m.Status,
		PublishedAt: m.PublishedAt,
		CreatedAt:   m.CreatedAt,
		UpdatedAt:   m.UpdatedAt,
	}
}
