// Package admin is the route group for logged-in admins (DESIGN §8.1, §8.3).
//
// Admin routes are served under /admin: a site registers "GET /vendors" and
// it is served at /admin/vendors. Every route requires an authenticated admin
// session, and routes registered with OwnerOnly also require the owner role.
// Handlers receive a Ctx with full data access.
//
// Site code never implements admin login, sessions or admin routing.
package admin
