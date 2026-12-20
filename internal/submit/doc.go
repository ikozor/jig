// Package submit implements the public-write primitive (DESIGN §8.2):
// idempotency tokens, honeypot and minimum time-to-submit checks, finding or
// creating the customer, server-side totals and booking conflicts, the new
// status and reference code, one transaction for core and extension rows, and
// the admin notification. Site code reaches it only through package public.
package submit
