package post

import (
	"context"
	"errors"

	"github.com/kazemmdev/gok/orm"
)

// Business logic for posts lives here, one small function per use case.
// Handlers only call these; when this file grows, split it per action
// (actions_publish.go, ...) with `gok make:action Post <Verb>`.

// ListPosts returns one page of posts, newest first.
func ListPosts(ctx context.Context, q ListPostsQuery) (*orm.Page[PostResource], error) {
	page, err := orm.Query[Post](ctx).
		Search(q.Search, "title", "body", "status").
		Latest().
		Paginate(q.Page, q.PerPage)
	if err != nil {
		return nil, err
	}
	return orm.MapPage(page, NewPostResource), nil
}

// GetPost returns one post by its public id.
func GetPost(ctx context.Context, id string) (PostResource, error) {
	m, err := findPost(ctx, id)
	if err != nil {
		return PostResource{}, err
	}
	return NewPostResource(m), nil
}

// CreatePost stores a new post.
func CreatePost(ctx context.Context, in PostInput) (PostResource, error) {
	m := Post{
		Status: "draft",
	}
	in.Fill(&m)
	if err := orm.Create(ctx, &m); err != nil {
		return PostResource{}, err
	}
	return NewPostResource(&m), nil
}

// UpdatePost changes an existing post.
func UpdatePost(ctx context.Context, id string, in PostInput) (PostResource, error) {
	m, err := findPost(ctx, id)
	if err != nil {
		return PostResource{}, err
	}
	in.Fill(m)
	if err := orm.Save(ctx, m); err != nil {
		return PostResource{}, err
	}
	return NewPostResource(m), nil
}

// DeletePost removes a post.
func DeletePost(ctx context.Context, id string) error {
	m, err := findPost(ctx, id)
	if err != nil {
		return err
	}
	return orm.Delete(ctx, m)
}

func findPost(ctx context.Context, id string) (*Post, error) {
	m, err := orm.FindBy[Post](ctx, "uuid", id)
	if errors.Is(err, orm.ErrNotFound) {
		return nil, ErrPostNotFound
	}
	return m, err
}
