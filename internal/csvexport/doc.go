// Package csvexport writes admin resource lists as CSV, escaping cells that
// start with =, +, - or @, and including PII columns only for the owner role
// (DESIGN §8.3).
package csvexport
