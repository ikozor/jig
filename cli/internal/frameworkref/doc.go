// Package frameworkref finds the Jig framework version a site pins and works
// with that exact version: it reads docs and templates from the
// checksum-verified module cache (go list -m -json) and runs version-locked
// checks with go run github.com/ikozor/jig/tool inside the site.
//
// The CLI never imports framework code, so a CLI release works with any
// framework release whose tool protocol it supports.
package frameworkref
