package public

import "github.com/ikozor/jig/internal/reqctx"

type base = reqctx.Base

// Ctx is what a public handler gets for one request: request and response
// methods, plus the public data methods (read public data, create core
// records). It never exposes the raw request, response writer or database.
type Ctx struct {
	base
}

// HandlerFunc handles a public route. Returning an error renders the site's
// error page and alerts the admins; use methods such as NotFound for
// expected outcomes.
type HandlerFunc func(c *Ctx) error
