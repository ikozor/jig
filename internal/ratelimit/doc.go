// Package ratelimit implements per-IP and per-type rate limits with counters
// stored in Postgres, so limits hold across restarts and instances
// (DESIGN §8.2).
package ratelimit
