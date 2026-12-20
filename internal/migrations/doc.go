// Package migrations embeds the framework's own migrations for the jig and
// jig_trash schemas (in sql/) and runs them, then the site's migrations for
// the app schema (DESIGN §7.1, §9.3). Framework migrations run as jig_owner,
// site migrations as app_migrator.
package migrations
