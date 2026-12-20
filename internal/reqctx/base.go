package reqctx

import (
	"context"
	"errors"

	"github.com/a-h/templ"
)

var ErrNotImplemented = errors.New("jig: not implemented")

type Base struct {
	ctx context.Context
}

// Context returns the request's context.
func (b *Base) Context() context.Context {
	if b.ctx == nil {
		return context.Background()
	}
	return b.ctx
}

// Param returns the value of a path wildcard, such as {id} in "GET /vendors/{id}".
func (b *Base) Param(name string) string { return "" }

// Query returns the first value of a URL query parameter.
func (b *Base) Query(name string) string { return "" }

// Text responds with a plain-text body.
func (b *Base) Text(status int, body string) error { return ErrNotImplemented }

// Render responds with a templ component, such as a page.
func (b *Base) Render(status int, component templ.Component) error { return ErrNotImplemented }

// Redirect responds with a redirect to a path on this site.
func (b *Base) Redirect(path string) error { return ErrNotImplemented }

// NotFound responds with the site's 404 page.
func (b *Base) NotFound() error { return ErrNotImplemented }
