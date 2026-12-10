// Package modules lists the service's feature modules. Each module is one
// folder (modules/<name>) with model, dto, actions, errors, handler and module.go.
// `gok make:module` adds new ones here.
package modules

import (
	"github.com/kazemmdev/gok"

	"example.com/blog/modules/category"
	"example.com/blog/modules/post"
	"example.com/blog/modules/user"
)

// All is mounted under API_PREFIX in this order.
var All = []gok.Module{
	category.Module,
	post.Module,
	user.Module,
}
