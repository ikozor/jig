// Package vendorlib implements jig add: it downloads a front-end library's ESM
// build into web/vendor/ and records it in jig.lock with a hash, with no
// Node.js or npm (DESIGN §10).
package vendorlib
