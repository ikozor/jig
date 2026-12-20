// Package admin is the route group for logged-in admins (DESIGN §8.1, §8.3).
//
// Every route here requires an authenticated admin session, and routes can be
// marked owner-only. Handlers receive the full data Handle. Site code also
// registers standalone app tables here as Resources to get the built-in list,
// detail, create, edit, status and CSV export screens.
//
// Site code never implements admin login, sessions or admin routing; those
// live in internal/auth, internal/session and internal/server.
package admin
