// Package provision creates a site's DigitalOcean infrastructure from a fixed
// spec with godo (App Platform app, managed Postgres and roles, Spaces
// buckets, env vars), using a scoped token from the OS keychain (DESIGN §12,
// §14).
package provision
