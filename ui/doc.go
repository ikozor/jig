// Package ui provides templ components that wire framework behavior into site
// pages (DESIGN §8.8, §10): the form helper that adds CSRF, idempotency and
// honeypot fields to public-write forms, SEO head tags, and asset links for the
// site's CSS and bundled TypeScript.
//
// Site code styles everything freely; these helpers supply only the parts that
// must be right for security or SEO.
package ui
