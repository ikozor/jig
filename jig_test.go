package jig_test

import (
	"errors"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/ikozor/jig"
	"github.com/ikozor/jig/admin"
	"github.com/ikozor/jig/public"
)

var files = fstest.MapFS{"jig.yaml": {Data: []byte("business:\n  name: Test\n")}}

func pub(*public.Ctx) error { return nil }
func adm(*admin.Ctx) error  { return nil }

func TestRunValidSite(t *testing.T) {
	site := jig.New(files)
	site.Public("GET /{$}", pub)
	site.Public("GET /tours", pub)
	site.Public("POST /tours", pub)
	site.Public("GET /products/{slug}", pub)
	site.Admin("GET /vendors", adm)
	site.Admin("GET /vendors/{id}", adm)
	site.Admin("POST /vendors/{id}/delete", adm, admin.OwnerOnly)

	if err := site.Run(); !errors.Is(err, jig.ErrNotImplemented) {
		t.Fatalf("Run() = %v, want ErrNotImplemented", err)
	}
}

func TestRunReportsProblems(t *testing.T) {
	tests := []struct {
		name  string
		setup func(*jig.Site)
		want  string
	}{
		{"missing method", func(s *jig.Site) { s.Public("/tours", pub) }, `like "GET /tours"`},
		{"unknown method", func(s *jig.Site) { s.Public("FETCH /tours", pub) }, "method must be one of"},
		{"host in pattern", func(s *jig.Site) { s.Public("GET example.com/tours", pub) }, "must not include a host"},
		{"bad wildcard", func(s *jig.Site) { s.Public("GET /tours/{id", pub) }, "bad wildcard"},
		{"duplicate", func(s *jig.Site) { s.Public("GET /tours", pub); s.Public("GET /tours", pub) }, "matches the same requests as"},
		{"nil handler", func(s *jig.Site) { s.Public("GET /tours", nil) }, "handler is nil"},
		{"public under /admin", func(s *jig.Site) { s.Public("GET /admin/vendors", pub) }, `site.Admin("GET /vendors"`},
		{"public at /admin", func(s *jig.Site) { s.Public("GET /admin", pub) }, "for admin routes"},
		{"reserved path", func(s *jig.Site) { s.Public("GET /robots.txt", pub) }, "/robots.txt is served by the framework"},
		{"reserved prefix", func(s *jig.Site) { s.Public("GET /_jig/app.js", pub) }, "/_jig/ is served by the framework"},
		{"admin with /admin prefix", func(s *jig.Site) { s.Admin("GET /admin/vendors", adm) }, `write "GET /vendors" instead`},
		{"admin duplicate", func(s *jig.Site) { s.Admin("GET /vendors", adm); s.Admin("GET /vendors", adm) }, "matches the same requests as"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			site := jig.New(files)
			tt.setup(site)
			err := site.Run()
			var setupErr *jig.SetupError
			if !errors.As(err, &setupErr) {
				t.Fatalf("Run() = %v, want a *SetupError", err)
			}
			if !strings.Contains(err.Error(), tt.want) {
				t.Errorf("Run() error:\n%v\nwant it to mention %q", err, tt.want)
			}
		})
	}
}

func TestRunReportsAllProblemsAtOnce(t *testing.T) {
	site := jig.New(files)
	site.Public("/a", pub)
	site.Public("GET /robots.txt", pub)
	site.Admin("GET /x", nil)

	var setupErr *jig.SetupError
	if err := site.Run(); !errors.As(err, &setupErr) || len(setupErr.Problems) != 3 {
		t.Fatalf("Run() = %v, want 3 problems", err)
	}
}

func TestNewChecksFiles(t *testing.T) {
	for name, fsys := range map[string]fstest.MapFS{"nil": nil, "no jig.yaml": {"other.txt": {}}} {
		t.Run(name, func(t *testing.T) {
			var site *jig.Site
			if fsys == nil {
				site = jig.New(nil)
			} else {
				site = jig.New(fsys)
			}
			if err := site.Run(); err == nil || !strings.Contains(err.Error(), "jig.yaml") {
				t.Fatalf("Run() = %v, want an error about jig.yaml", err)
			}
		})
	}
}

func TestRunTwice(t *testing.T) {
	site := jig.New(files)
	site.Run()
	if err := site.Run(); err == nil || !strings.Contains(err.Error(), "more than once") {
		t.Fatalf("second Run() = %v, want an error", err)
	}
}

func TestRegisterAfterRunPanics(t *testing.T) {
	site := jig.New(files)
	site.Run()
	defer func() {
		if recover() == nil {
			t.Fatal("site.Public after Run did not panic")
		}
	}()
	site.Public("GET /late", pub)
}
