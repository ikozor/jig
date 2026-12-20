// Package app is this site's code. Register adds every route, admin screen
// and extension the site has.
package app

import (
	"github.com/ikozor/jig"
	"github.com/ikozor/jig/admin"
)

// Register adds everything this site serves.
func Register(site *jig.Site) {
	site.Public("GET /{$}", home)
	site.Public("GET /tours", tourForm)
	site.Public("POST /tours", requestTour)

	site.Admin("GET /vendors", listVendors)
	site.Admin("GET /vendors/{id}", showVendor)
	site.Admin("POST /vendors/{id}/delete", deleteVendor, admin.OwnerOnly)
}
