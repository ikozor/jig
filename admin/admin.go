package admin

import (
	"github.com/ikozor/jig/internal/reqctx"
	"github.com/ikozor/jig/internal/routeopt"
)

type base = reqctx.Base

// Ctx is what an admin handler gets for one request: request and response
// methods, the logged-in admin, and full data access.
type Ctx struct {
	base
}

// HandlerFunc handles an admin route. Returning an error renders the admin
// error page and alerts the admins.
type HandlerFunc func(c *Ctx) error

// RouteOption changes how an admin route is registered.
type RouteOption func(*routeopt.Options)

// OwnerOnly restricts a route to admins with the owner role.
var OwnerOnly RouteOption = func(o *routeopt.Options) { o.OwnerOnly = true }
