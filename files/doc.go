// Package files is the site-facing API for admin uploads (DESIGN §8.4). Every
// upload is either Public (re-encoded to WebP, EXIF stripped, served from the
// public bucket) or Private (private bucket, admin-only short-lived signed
// URLs). There is no default: site code must choose one.
//
// Storage and image processing live in internal/storage.
package files
