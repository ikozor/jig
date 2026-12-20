// Package public is the route group reachable by anyone (DESIGN §8.1, §8.2).
//
// Handlers registered here receive a Handle that can only read public data
// (active products, open booking slots, app queries marked -- @public) and
// create core records through the public-write primitive. Handle has no
// update or delete methods on purpose: a public handler that tries to change
// existing data must fail to compile.
//
// Never add a method to Handle that modifies or deletes existing rows, reads
// non-public data, or returns the admin data handle.
package public
