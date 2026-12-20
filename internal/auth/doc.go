// Package auth implements admin login with single-use email codes that are
// rate-limited, short-lived and compared in constant time; responses never
// reveal whether an email belongs to an admin (DESIGN §9.2). It also creates
// the owner admin at startup from JIG_OWNER_EMAIL (§12) and checks the owner
// and staff roles.
package auth
