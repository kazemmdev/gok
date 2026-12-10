package post

import "github.com/kazemmdev/gok/web"

// Handler maps HTTP to the actions. Keep it thin: read the request, call one
// action, write the response. Rules belong in actions.go.
type Handler struct{}

func (Handler) Index(c *web.Ctx) error {
	page, err := ListPosts(c.Context(), ListPostsQuery{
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
	res, err := GetPost(c.Context(), c.Param("id"))
	if err != nil {
		return err
	}
	return c.Success(res)
}

func (Handler) Store(c *web.Ctx) error {
	var in PostInput
	if err := c.Bind(&in); err != nil {
		return err
	}
	res, err := CreatePost(c.Context(), in)
	if err != nil {
		return err
	}
	return c.Created(res)
}

func (Handler) Update(c *web.Ctx) error {
	var in PostInput
	if err := c.Bind(&in); err != nil {
		return err
	}
	res, err := UpdatePost(c.Context(), c.Param("id"), in)
	if err != nil {
		return err
	}
	return c.Success(res)
}

func (Handler) Destroy(c *web.Ctx) error {
	if err := DeletePost(c.Context(), c.Param("id")); err != nil {
		return err
	}
	return c.Message("post deleted.")
}

func (Handler) Publish(c *web.Ctx) error {
	res, err := PublishPost(c.Context(), c.Param("id"))
	if err != nil {
		return err
	}
	return c.Success(res)
}
