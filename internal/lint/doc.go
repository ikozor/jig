// Package lint holds the checks that run inside a site through the tool
// command (DESIGN §7.3, §8.2, §9.3): Go lints (no templ.Raw, input structs
// must not embed models) and the migration lint (column types, forbidden
// names, PII marking, destructive statements). Lints give feedback; security
// never depends on them alone (§9.4).
package lint
