package post

import (
	"context"
	"time"

	"github.com/kazemmdev/gok/orm"
)

// PublishPost marks a draft as published now. Publishing twice is a conflict.
func PublishPost(ctx context.Context, id string) (PostResource, error) {
	m, err := findPost(ctx, id)
	if err != nil {
		return PostResource{}, err
	}
	if m.Status == "published" {
		return PostResource{}, ErrPostAlreadyPublished
	}
	now := time.Now().UTC().Truncate(time.Second)
	m.Status, m.PublishedAt = "published", &now
	if err := orm.Save(ctx, m); err != nil {
		return PostResource{}, err
	}
	return NewPostResource(m), nil
}
