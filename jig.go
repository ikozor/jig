package jig

import (
	"errors"

	"github.com/ikozor/jig/admin"
	"github.com/ikozor/jig/public"
)

// ErrNotImplemented is returned by parts of the framework that are not built yet.
var ErrNotImplemented = errors.New("jig: not implemented")

// Site describes a site. Routes can only be added through the two route
// groups; there is no other way to register a handler (DESIGN §8.1).
type Site struct {
	// Public registers routes reachable by anyone.
	Public func(r *public.Router)
	// Admin registers routes that require a logged-in admin.
	Admin func(r *admin.Router)
}

// Run validates the site's configuration, runs the startup self-checks and
// serves the site until it is shut down.
func Run(site Site) error {
	return ErrNotImplemented
}
