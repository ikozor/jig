package setup

import (
	"errors"
	"fmt"
	"io/fs"
	"path/filepath"
	"runtime"
	"slices"
	"strings"

	"github.com/ikozor/jig/admin"
	"github.com/ikozor/jig/internal/routeopt"
	"github.com/ikozor/jig/public"
)

type Registry struct {
	routes   []route
	problems []error
	started  bool
}

func NewRegistry(files fs.FS) *Registry {
	return &Registry{problems: checkSiteFiles(files)}
}

func (r *Registry) AddPublic(pattern string, handler public.HandlerFunc) {
	r.panicIfStarted("Public")
	r.routes = append(r.routes, route{
		group:         publicGroup,
		pattern:       pattern,
		registeredAt:  siteCallerLocation(),
		handlerIsNil:  handler == nil,
		publicHandler: handler,
	})
}

func (r *Registry) AddAdmin(pattern string, handler admin.HandlerFunc, opts ...admin.RouteOption) {
	r.panicIfStarted("Admin")
	r.routes = append(r.routes, route{
		group:        adminGroup,
		pattern:      pattern,
		registeredAt: siteCallerLocation(),
		handlerIsNil: handler == nil,
		adminHandler: handler,
		options:      collectOptions(opts),
	})
}

func (r *Registry) Start() error {
	if r.started {
		return errStartedTwice
	}
	r.started = true
	problems := append(slices.Clone(r.problems), validateRoutes(r.routes)...)
	if len(problems) > 0 {
		return &Error{Problems: problems}
	}
	return nil
}

var errStartedTwice = errors.New("jig: Run was called more than once")

func (r *Registry) panicIfStarted(method string) {
	if r.started {
		panic(fmt.Sprintf("jig: site.%s called after site.Run; register everything in app.Register before Run", method))
	}
}

func checkSiteFiles(files fs.FS) []error {
	if files == nil {
		return []error{errors.New("jig.New was given no files: embed jig.yaml with //go:embed and pass it in")}
	}
	if _, err := fs.Stat(files, "jig.yaml"); err != nil {
		return []error{fmt.Errorf("jig.yaml not found in the files given to jig.New: add it to the //go:embed line (%v)", err)}
	}
	return nil
}

func collectOptions(opts []admin.RouteOption) routeopt.Options {
	var options routeopt.Options
	for _, opt := range opts {
		if opt != nil {
			opt(&options)
		}
	}
	return options
}

func siteCallerLocation() string {
	callers := make([]uintptr, 32)
	frames := runtime.CallersFrames(callers[:runtime.Callers(2, callers)])
	for {
		frame, more := frames.Next()
		if !isFrameworkFunction(frame.Function) {
			return shortLocation(frame.File, frame.Line)
		}
		if !more {
			return ""
		}
	}
}

func isFrameworkFunction(name string) bool {
	return strings.HasPrefix(name, "github.com/ikozor/jig.") ||
		strings.HasPrefix(name, "github.com/ikozor/jig/internal/")
}

func shortLocation(file string, line int) string {
	dir, name := filepath.Split(file)
	return fmt.Sprintf("%s/%s:%d", filepath.Base(dir), name, line)
}
