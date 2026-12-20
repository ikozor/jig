// Package public is the route group reachable by anyone (DESIGN §8.1, §8.2).
//
// A public handler receives a Ctx. Its data methods read public data (active
// products, open booking slots, app queries marked -- @public) and create core
// records through the public-write primitive.
//
// Ctx has no method that modifies or deletes existing rows, reads non-public
// data, or exposes the raw request, response writer or database.
package public
