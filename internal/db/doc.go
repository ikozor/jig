// Package db opens the Postgres connection pool, provides transaction helpers,
// and knows which database role (jig_owner, app_migrator, app_runtime) each
// operation uses (DESIGN §9.2). The running site connects only as app_runtime.
package db
