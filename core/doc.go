// Package core defines the framework-owned business records: products,
// customers, orders, order items, bookings, inquiries and files (DESIGN §7.2),
// plus status meanings (§7.4) and reference codes (§7.5).
//
// These are read models. Visitors never bind to them directly: a public input
// struct must not be or embed a core type (§8.2), and server-owned fields such
// as status, totals and timestamps are set only by the framework.
package core
