package setup

import (
	"fmt"
	"net/http"
	"slices"
	"strings"

	"github.com/ikozor/jig/admin"
	"github.com/ikozor/jig/internal/routeopt"
	"github.com/ikozor/jig/public"
)

type routeGroup int

const (
	publicGroup routeGroup = iota
	adminGroup
)

func (g routeGroup) String() string {
	if g == adminGroup {
		return "admin"
	}
	return "public"
}

const adminPathPrefix = "/admin"

var allowedMethods = []string{"GET", "POST", "PUT", "PATCH", "DELETE"}

var (
	frameworkPaths        = []string{"/robots.txt", "/sitemap.xml", "/healthz"}
	frameworkPathPrefixes = []string{"/_jig/"}
)

type route struct {
	group         routeGroup
	pattern       string
	registeredAt  string
	handlerIsNil  bool
	publicHandler public.HandlerFunc
	adminHandler  admin.HandlerFunc
	options       routeopt.Options
}

type servedRoute struct {
	route
	servedPattern string
}

func validateRoutes(routes []route) []error {
	var problems []error
	mux := http.NewServeMux()
	var served []servedRoute
	for _, rt := range routes {
		if rt.handlerIsNil {
			problems = append(problems, rt.problem("the handler is nil"))
		}
		servedPattern, err := rt.servedPattern()
		if err != nil {
			problems = append(problems, err)
			continue
		}
		if err := registerOnServeMux(mux, servedPattern); err != nil {
			problems = append(problems, rt.registrationProblem(served, servedPattern, err))
			continue
		}
		served = append(served, servedRoute{route: rt, servedPattern: servedPattern})
	}
	return problems
}

func (rt route) describe() string {
	description := fmt.Sprintf("%s route %q", rt.group, rt.pattern)
	if rt.registeredAt != "" {
		description += " (" + rt.registeredAt + ")"
	}
	return description
}

func (rt route) problem(format string, args ...any) error {
	return fmt.Errorf("%s: %s", rt.describe(), fmt.Sprintf(format, args...))
}

func (rt route) servedPattern() (string, error) {
	fields := strings.Fields(rt.pattern)
	if len(fields) != 2 {
		return "", rt.problem(`write it as a method and a path, like "GET /tours"`)
	}
	method, path := fields[0], fields[1]
	if !slices.Contains(allowedMethods, method) {
		return "", rt.problem("the method must be one of %s", strings.Join(allowedMethods, ", "))
	}
	if !strings.HasPrefix(path, "/") {
		return "", rt.problem(`the path must start with "/" and must not include a host`)
	}
	if rt.group == adminGroup {
		return rt.servedAdminPattern(method, path)
	}
	return rt.servedPublicPattern(method, path)
}

func (rt route) servedAdminPattern(method, path string) (string, error) {
	if isUnderAdminPrefix(path) {
		return "", rt.problem("admin routes are already served under /admin; write %q instead", method+" "+strings.TrimPrefix(path, adminPathPrefix))
	}
	return method + " " + adminPathPrefix + path, nil
}

func (rt route) servedPublicPattern(method, path string) (string, error) {
	if isUnderAdminPrefix(path) {
		return "", rt.problem("paths under /admin are for admin routes; register it with site.Admin(%q, …)", method+" "+strings.TrimPrefix(path, adminPathPrefix))
	}
	if frameworkPath, ok := matchingFrameworkPath(path); ok {
		return "", rt.problem("%s is served by the framework and can't be used", frameworkPath)
	}
	return method + " " + path, nil
}

func (rt route) registrationProblem(served []servedRoute, servedPattern string, muxErr error) error {
	for _, earlier := range served {
		if patternsConflict(earlier.servedPattern, servedPattern) {
			return rt.problem("matches the same requests as %s", earlier.describe())
		}
	}
	return rt.problem("%v", muxErr)
}

func isUnderAdminPrefix(path string) bool {
	return path == adminPathPrefix || strings.HasPrefix(path, adminPathPrefix+"/")
}

func matchingFrameworkPath(path string) (string, bool) {
	if slices.Contains(frameworkPaths, path) {
		return path, true
	}
	for _, prefix := range frameworkPathPrefixes {
		if strings.HasPrefix(path, prefix) {
			return prefix, true
		}
	}
	return "", false
}

func patternsConflict(first, second string) bool {
	mux := http.NewServeMux()
	mux.Handle(first, http.NotFoundHandler())
	return registerOnServeMux(mux, second) != nil
}

func registerOnServeMux(mux *http.ServeMux, pattern string) (err error) {
	defer func() {
		if panicValue := recover(); panicValue != nil {
			err = fmt.Errorf("%s", strings.TrimPrefix(fmt.Sprint(panicValue), fmt.Sprintf("parsing %q: ", pattern)))
		}
	}()
	mux.Handle(pattern, http.NotFoundHandler())
	return nil
}
