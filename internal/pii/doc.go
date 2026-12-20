// Package pii finds personal data (fields tagged pii:"true" and core PII
// columns), redacts it from logs and error emails, and powers owner-only
// customer data export and deletion and the generated privacy policy
// (DESIGN §8.6).
package pii
