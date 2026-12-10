package category

import "github.com/kazemmdev/gok/web"

// Handler maps HTTP to the actions. Keep it thin: read the request, call one
// action, write the response. Rules belong in actions.go.
type Handler struct{}

func (Handler) Index(c *web.Ctx) error {
	page, err := ListCategories(c.Context(), ListCategoriesQuery{
		Page:    c.QueryInt("page", 1),
		PerPage: c.QueryInt("per_page", 15),
		Search:  c.Query("search"),
	})
	if err != nil {
		return err
	}
	return c.Success(page)
}

func (Handler) Show(c *web.Ctx) error {
	res, err := GetCategory(c.Context(), c.Param("id"))
	if err != nil {
		return err
	}
	return c.Success(res)
}

func (Handler) Store(c *web.Ctx) error {
	var in CategoryInput
	if err := c.Bind(&in); err != nil {
		return err
	}
	res, err := CreateCategory(c.Context(), in)
	if err != nil {
		return err
	}
	return c.Created(res)
}

func (Handler) Update(c *web.Ctx) error {
	var in CategoryInput
	if err := c.Bind(&in); err != nil {
		return err
	}
	res, err := UpdateCategory(c.Context(), c.Param("id"), in)
	if err != nil {
		return err
	}
	return c.Success(res)
}

func (Handler) Destroy(c *web.Ctx) error {
	if err := DeleteCategory(c.Context(), c.Param("id")); err != nil {
		return err
	}
	return c.Message("category deleted.")
}
