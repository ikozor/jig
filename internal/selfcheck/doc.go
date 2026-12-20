// Package selfcheck runs at startup and refuses to start the site if the Jig
// module is replaced or not checksum-verified (via debug.ReadBuildInfo), or if
// jig.yaml is invalid (DESIGN §9.4).
package selfcheck
