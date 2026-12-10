package user

import "github.com/kazemmdev/gok/web"

// Handler maps HTTP to the actions. Keep it thin: read the request, call one
// action, write the response. Rules belong in actions.go.
type Handler struct{}

func (Handler) Register(c *web.Ctx) error {
	var in RegisterInput
	if err := c.Bind(&in); err != nil {
		return err
	}
	res, err := Register(c.Context(), in)
	if err != nil {
		return err
	}
	return c.Created(res)
}

func (Handler) Login(c *web.Ctx) error {
	var in LoginInput
	if err := c.Bind(&in); err != nil {
		return err
	}
	res, err := Login(c.Context(), in)
	if err != nil {
		return err
	}
	return c.Success(res)
}

func (Handler) Me(c *web.Ctx) error {
	res, err := CurrentUser(c.Context())
	if err != nil {
		return err
	}
	return c.Success(res)
}
