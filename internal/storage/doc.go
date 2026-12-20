// Package storage talks to DigitalOcean Spaces (public and private buckets),
// creates short-lived signed URLs, and re-encodes uploaded images to WebP with
// EXIF stripped, under memory and time limits (DESIGN §8.4).
package storage
