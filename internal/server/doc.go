// Package server runs the HTTP server: mounting the route groups, graceful
// shutdown, the health check endpoint and small database pool sizing
// (DESIGN §8.1, §15). It is the only place routes are attached to the mux;
// there is no way to add a route outside the public and admin groups.
package server
