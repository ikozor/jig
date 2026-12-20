// Package notify queues admin notifications in a Postgres outbox and sends at
// most one email per type every ~10 minutes (DESIGN §8.7). Notifications carry
// the type, reference codes and an admin link, never customer-written text.
package notify
