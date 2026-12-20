// Package jig is the entry point for a site built on Jig.
//
// A site's main package fills in a Site and calls Run. Site code may import
// only this package and its public subpackages (public, admin, core, ui,
// slots, files). Everything security-critical lives under internal/, which
// Go does not let a site import (DESIGN §4, §9.4).
package jig
