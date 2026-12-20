package jig

import (
	"io/fs"

	"github.com/ikozor/jig/admin"
	"github.com/ikozor/jig/internal/reqctx"
	"github.com/ikozor/jig/internal/setup"
	"github.com/ikozor/jig/public"
)

// ErrNotImplemented is returned by parts of the framework that are not built yet.
var ErrNotImplemented = reqctx.ErrNotImplemented

// SetupError lists every problem Run found in a site's setup.
type SetupError = setup.Error

// Site is a site being set up. Create it with New, register everything on
// it, then call Run:
//
//	//go:embed jig.yaml
//	var files embed.FS
//
//	func main() {
//		site := jig.New(files)
//		app.Register(site)
//		log.Fatal(site.Run())
//	}
type Site struct {
	registry *setup.Registry
}

// New starts a site. files must contain the site's jig.yaml.
func New(files fs.FS) *Site {
	return &Site{registry: setup.NewRegistry(files)}
}

// Public registers a route anyone can reach. pattern is a method and a
// path, as in "GET /tours" or "POST /tours"; paths may use {wildcards}.
func (s *Site) Public(pattern string, handler public.HandlerFunc) {
	s.registry.AddPublic(pattern, handler)
}

// Admin registers a route for logged-in admins, served under /admin:
// "GET /vendors" is served at /admin/vendors. Pass admin.OwnerOnly to
// restrict it to the owner.
func (s *Site) Admin(pattern string, handler admin.HandlerFunc, opts ...admin.RouteOption) {
	s.registry.AddAdmin(pattern, handler, opts...)
}

// Run checks the site's setup and serves it until it is shut down. If the
// setup has problems, Run returns a *SetupError listing all of them and
// serves nothing.
func (s *Site) Run() error {
	if err := s.registry.Start(); err != nil {
		return err
	}
	return ErrNotImplemented
}
