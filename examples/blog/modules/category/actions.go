package category

import (
	"context"
	"errors"

	"github.com/kazemmdev/gok/orm"
)

// Business logic for categories lives here, one small function per use case.
// Handlers only call these; when this file grows, split it per action
// (actions_publish.go, ...) with `gok make:action Category <Verb>`.

// ListCategories returns one page of categories, newest first.
func ListCategories(ctx context.Context, q ListCategoriesQuery) (*orm.Page[CategoryResource], error) {
	page, err := orm.Query[Category](ctx).
		Search(q.Search, "name").
		Latest().
		Paginate(q.Page, q.PerPage)
	if err != nil {
		return nil, err
	}
	return orm.MapPage(page, NewCategoryResource), nil
}

// GetCategory returns one category by its public id.
func GetCategory(ctx context.Context, id string) (CategoryResource, error) {
	m, err := findCategory(ctx, id)
	if err != nil {
		return CategoryResource{}, err
	}
	return NewCategoryResource(m), nil
}

// CreateCategory stores a new category.
func CreateCategory(ctx context.Context, in CategoryInput) (CategoryResource, error) {
	m := Category{}
	in.Fill(&m)
	if err := orm.Create(ctx, &m); err != nil {
		return CategoryResource{}, err
	}
	return NewCategoryResource(&m), nil
}

// UpdateCategory changes an existing category.
func UpdateCategory(ctx context.Context, id string, in CategoryInput) (CategoryResource, error) {
	m, err := findCategory(ctx, id)
	if err != nil {
		return CategoryResource{}, err
	}
	in.Fill(m)
	if err := orm.Save(ctx, m); err != nil {
		return CategoryResource{}, err
	}
	return NewCategoryResource(m), nil
}

// DeleteCategory removes a category.
func DeleteCategory(ctx context.Context, id string) error {
	m, err := findCategory(ctx, id)
	if err != nil {
		return err
	}
	return orm.Delete(ctx, m)
}

func findCategory(ctx context.Context, id string) (*Category, error) {
	m, err := orm.FindBy[Category](ctx, "uuid", id)
	if errors.Is(err, orm.ErrNotFound) {
		return nil, ErrCategoryNotFound
	}
	return m, err
}
