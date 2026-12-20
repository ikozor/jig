// Package middleware is the request pipeline every route passes through
// (DESIGN §9.2): security headers and strict CSP, CSRF protection, request
// body limits, real client IP detection, and panic recovery that triggers the
// rate-limited error email (§8.7). The framework applies these; site code
// cannot turn them off.
package middleware
