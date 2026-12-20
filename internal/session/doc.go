// Package session stores admin sessions on the server: HttpOnly, Secure,
// SameSite=Lax cookies, a new ID on login, idle and absolute timeouts, and
// revocation (DESIGN §9.2).
package session
