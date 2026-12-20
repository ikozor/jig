// Package trash tracks columns and tables retired by site migrations, restores
// them through generated migrations, and permanently purges trash after 30
// days under a Postgres advisory lock (DESIGN §9.3).
package trash
