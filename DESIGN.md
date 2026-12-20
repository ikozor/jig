# Jig

**A Go web framework that lets non-developers build secure small-business websites with AI agents.**

> In woodworking, a jig is a prebuilt guide that lets anyone make precise, repeatable, safe cuts. Jig works the same way. The framework is the guide, and the agent does the building.

Status: design, v0. Supersedes the original Sindri design (commit `4958a0d`). The review that led to this document is in `CLAUDE_REVIEW.md`.

---

## 1. Problem

AI agents let anyone build software, but they still miss a lot, especially security. AI app builders that write their own backends have shipped apps that leaked customer data. Site builders like Wix are safe but generic, and they don't use what agents can do: you can tell a site was made with Wix.

Jig's own users are a handful of family-owned small businesses (an event venue, a florist, and three more on the way). They already pay for AI subscriptions and want websites built exactly the way they like. But they aren't developers. They can't tell when an agent has built something insecure or broken, and the one developer in the family doesn't have time to build every site or review every change.

Jig bakes the hard and dangerous parts into the framework, so a non-developer's agent can build a fully custom site without being able to make it insecure.

## 2. Goals and non-goals

### Goals (v1)

- A business owner, working only through an AI agent, can build and change a custom site that has a public storefront and a secure admin panel.
- Customers can place orders, request bookings and send inquiries. Admins manage these in the admin panel.
- Security doesn't depend on the agent following instructions, or on anyone reviewing code.
- Agent mistakes that lose data can be recovered.
- Nothing needs to be installed except `git` and an AI agent app.
- Deploys go to DigitalOcean App Platform, on infrastructure each business owns.

### Non-goals (v1)

- Online payments (Stripe comes later; orders are designed to make room for it).
- Customer accounts or customer-facing email.
- Public file uploads.
- Preview environments (there is local dev and production only).
- Mandatory human code review.
- Monitoring and alerting beyond a basic error email.
- A commercial product or multi-tenant hosting.

## 3. People

| Who | What they do | How they touch Jig |
|---|---|---|
| **Site owner** (family member) | Decides what the site should be and look like | Talks to an AI agent (Claude Code in the Claude desktop app, or another agent that reads `AGENTS.md`). Never edits code directly. |
| **Agent** | Builds and changes the site | Uses the `jig` CLI, the Jig MCP server and `AGENTS.md`. Works on the site repo. |
| **Admin / staff** | Run the business day to day | Use the admin panel: manage orders, bookings, inquiries, products, files. |
| **Customer** | Buys, books, asks | Uses the public site as a guest. No account, no emails from the site. |
| **Maintainer** (the framework author) | Builds Jig; helps when something breaks | Added as a collaborator on each business's GitHub and DigitalOcean for support. Not a required reviewer. |

## 4. Design principles

1. **Security lives where agents can't reach it.** Every security guarantee is enforced by framework code, the Go type system, or Postgres permissions. Lints, CI and agent rules give feedback; they are never the only protection (§8.3).
2. **Total freedom in the browser, strict rules on the server.** Agents can build any page, layout, animation or client-side interaction. Browser code can't weaken server guarantees.
3. **The framework owns the data that matters.** Core business tables (orders, bookings, inquiries, …) and every public write path are framework code, written and tested once. Agents extend them; they never replace them.
4. **Nothing gets lost.** Every customer submission lands in a framework-owned table, shows up in the admin "new" queue, and notifies the admins.
5. **Mistakes are recoverable.** Agents can't permanently delete data. A database dump runs before every migration.
6. **Only Go.** No Node.js, no Docker on the owner's machine. `jig` downloads what it needs.
7. **Same infrastructure for every site.** Provisioning is a deterministic command, not freeform agent work.

## 5. Architecture overview

```
┌────────────────────────── Site repo (owned by the business, edited by agents) ─────────────────────────┐
│  pages/ components/ (templ)   web/ (TypeScript, Tailwind, vendored libraries)   app/ (Go handlers)     │
│  migrations/app/ (extension tables)   queries/ (sqlc)   jig.yaml   AGENTS.md   Dockerfile              │
└────────────────────────────────────────────────────┬───────────────────────────────────────────────────┘
                                                     │ imports (pinned, checksum-verified)
┌────────────────────────── Jig framework module (immutable from the site repo) ─────────────────────────┐
│  HTTP server, middleware, security headers, CSP, CSRF, sessions, rate limits                           │
│  Route groups (public / admin), public-write primitive, admin resources, CSV export                    │
│  Core tables + migrations (jig schema), status workflow, notifications, mail, files, time/slots, SEO   │
│  Startup self-checks                                                                                   │
└────────────────────────────────────────────────────────────────────────────────────────────────────────┘
          ▲                                       ▲
   jig CLI (init, dev, check, ship,         Jig MCP server (check, docs lookup,
   provision, migrate, trash, add, …)       status), used by agents
```

**Deliverables:**

- **Framework module:** the Go module every site imports.
- **`jig` CLI:** a single binary; installs its own toolchain.
- **Starter template:** what `jig init` copies.
- **Jig MCP server:** exposes checks, framework docs and project status as agent tools.
- **Install page:** step-by-step setup for a non-developer.
- **Optional:** a reusable GitHub Actions workflow hosted in the Jig repo.

## 6. Tech stack

| Layer | Choice |
|---|---|
| Language | Go (pinned toolchain, downloaded by `jig`) |
| HTTP | `net/http`, wrapped by Jig's route groups |
| Database | PostgreSQL 18 (DigitalOcean managed in production, embedded Postgres locally via `fergusstrange/embedded-postgres`) |
| Queries / migrations | sqlc, goose |
| Templates | templ |
| Styling | Tailwind CSS (standalone binary) |
| Client code | TypeScript bundled by embedded esbuild; htmx optional (`allowEval = false`) |
| Images | gen2brain/webp, gen2brain/heic (memory-capped, with timeouts) |
| Browser checks | Headless Chromium via chromedp or rod (downloaded and pinned by `jig`) |
| Hosting | DigitalOcean App Platform (Dockerfile build), Managed PostgreSQL, Spaces |
| Mail | SMTP by default (e.g. Gmail app password), HTTPS API fallback |
| Provisioning | DigitalOcean Go client (`godo`) |

## 7. Data model

### 7.1 Schemas and ownership

| Postgres schema | Owned by | Contents | Who can change its structure |
|---|---|---|---|
| `jig` | Framework | Core tables, framework internals | Only framework migrations (shipped in Jig releases) |
| `app` | Site | Extension tables and site-specific tables | Site migrations, written by agents |
| `jig_trash` | Framework | Tables and columns "deleted" by site migrations | Framework purge job only |

Database roles enforce this (§9.2), so an agent migration that tries to alter a core table fails in Postgres itself.

### 7.2 Core tables (framework-owned, locked)

Sketch only; exact columns are decided during implementation. Common conventions:
- every table has `id uuid`, `created_at`, `updated_at` (all `timestamptz`)
- money is `bigint` cents
- all times are stored in UTC and shown in the business's time zone

| Table | Purpose | Key columns (sketch) |
|---|---|---|
| `admins` | People who can log into the admin panel | `email`, `role` (`owner` / `staff`), `disabled_at` |
| `customers` | One record per person across all their submissions; enables data export and deletion | `name`, `email`, `phone` (all PII) |
| `products` | Things the business shows or sells; publicly readable | `name`, `slug`, `description`, `price_cents`, `active`, `sort_order` |
| `orders` | A customer's order request | `ref_code`, `customer_id`, `status`, `total_cents` (computed by the server), `payment_status` (reserved for Stripe, unused in v1), `internal_notes` |
| `order_items` | Lines of an order | `order_id`, `product_id`, `quantity`, `unit_price_cents` (copied from the product at order time) |
| `bookings` | Anything that occupies a resource for a period of time (tours, events, appointments, rentals) | `ref_code`, `customer_id`, `status`, `resource` (key from `jig.yaml`), `during tstzrange`, `internal_notes` |
| `inquiries` | Messages from the public | `ref_code`, `customer_id`, `status`, `message`, `internal_notes` |
| `files` | Admin uploads: contracts (private), product and site photos (public) | `visibility`, `storage_key`, `content_type`, `size`, `record_type` + `record_id`, `uploaded_by` |
| `audit_log` | Who changed what | `admin_id`, `action`, `record_type`, `record_id`, `changes jsonb` |

**Framework internals** (also in `jig`): sessions, login codes, rate-limit counters, notification outbox, idempotency keys, migration and trash metadata.

**Constraints the framework provides once, for every site:**
- `bookings` has an exclusion constraint so two active bookings for the same `resource` can't overlap. This covers tours, events and appointments without site code.
- `ref_code` is unique.
- Text columns have length limits.
- Status values are validated against `jig.yaml` (§7.4).

### 7.3 Extension tables (agent-owned)

When a site needs more fields, the agent creates a table in the `app` schema linked to a core table. For example:

- `app.event_details(booking_id → jig.bookings, guest_count, start_time, add_ons, …)` for the venue
- `app.flower_details(product_id → jig.products, color, type)` for the florist
- `app.delivery(order_id → jig.orders, address, delivery_date, card_message)`

Agents may also create standalone `app` tables for things like a vendor directory. Public routes can never write to standalone tables (§8.1).

**Rules, enforced by the migration lint (§9.3):**
- Allowed column types: `uuid`, `text` with a length `CHECK`, `integer`/`bigint`, `boolean`, `date`, `timestamptz`, `tstzrange`. Money is always `bigint` cents. No `timestamp`, `float`, `real`, `money`, or `serial`.
- Column names like `password`, `ssn`, `card_number`, `cvv` and `dob` are rejected.
- Personal data columns must be marked PII (§8.6).
- Capacity and uniqueness rules are database constraints, never "check, then insert" in Go.

### 7.4 Statuses

Each core record type (orders, bookings, inquiries) has a status. Each site names its own steps in `jig.yaml`. Every step maps to one fixed **meaning** that the framework understands:

| Meaning | Framework behavior |
|---|---|
| `new` | Exactly one per type. Every public submission starts here. Shows in the admin "new" queue and triggers an admin notification. |
| `active` | Any number. In progress. For bookings, blocks the resource's time range. |
| `done` | Finished successfully. |
| `cancelled` | Finished, not happening. Frees booking time ranges. |

```yaml
# jig.yaml (excerpt)
business:
  name: Hidden Palace
  timezone: America/Los_Angeles
statuses:
  bookings:
    - { name: Tour requested, meaning: new }
    - { name: Tour scheduled, meaning: active }
    - { name: Contract sent,  meaning: active }
    - { name: Booked,         meaning: active }
    - { name: Event done,     meaning: done }
    - { name: Cancelled,      meaning: cancelled }
booking_resources:
  - { key: indoor, name: Indoor venue }
  - { key: tent,   name: Outdoor tent }
```

### 7.5 Reference codes

Every order, booking and inquiry gets a short human-readable code in addition to its UUID. It's 8 characters from an alphabet without look-alike characters, with a site prefix (e.g. `HP-7K3M9QX2`). It's shown on the confirmation page ("save this number"), used when customers contact the business, and searchable in the admin panel. It is not a credential: no public page shows a record by its code.

## 8. Server primitives

These are the building blocks agents use. Names are illustrative; the exact API is decided during implementation.

### 8.1 Route groups

All routes are registered in one of two groups. There's no other way to add a route.

A site registers its routes on a builder: `site := jig.New(files)`, then `site.Public(...)` and `site.Admin(...)`, then `site.Run()`. Admin routes are served under `/admin`. Handlers receive a context for their group (`*public.Ctx` or `*admin.Ctx`), never the raw request or response writer.

- **`public`:** reachable by anyone. Handlers receive a **public data handle** that can only:
  - read public data: active products, open booking slots, and `app` queries marked `-- @public` that are `SELECT`s
  - create core records through the public-write primitive (§8.2)
- **`admin`:** requires a logged-in admin; owner-only routes are marked. Handlers receive the full data handle.

The public handle is a separate Go type, so a public handler that tries to update or delete data doesn't compile.

### 8.2 Public writes

There's one primitive for everything a customer submits. The agent provides:
- an **input struct** with only the fields a visitor may set, each with validation and a maximum length
- an optional **extension builder** that inserts the extension row (e.g. `app.event_details`) in the same transaction
- the confirmation page

The framework provides:
- CSRF protection, a request size limit and field length limits
- rate limiting (per IP and per type, stored in Postgres), plus a honeypot field and a minimum time-to-submit
- an idempotency token, so double submits don't create two records
- finding or creating the `customers` row
- server-side computation of anything that matters: order totals from current product prices, booking conflicts from the exclusion constraint
- status set to the type's `new` step, and a reference code
- a single transaction for core + extension rows
- an admin notification (§8.7)

Lint rule: an input struct can't be (or embed) a database model type. Server-owned fields (`status`, totals, timestamps) can't be set by visitors.

### 8.3 Admin resources

Core tables have built-in admin screens: list with search, filters and the "new" queue; detail; create; edit; status changes; and the audit log. Extension fields appear on the core record's detail page. Agents register standalone `app` tables (e.g. vendors) as admin resources and get the same screens. Agents never write admin login, sessions or admin routing.

**CSV export** is built into admin resources:
- exports the filtered list
- escapes spreadsheet formulas (cells starting with `=`, `+`, `-` or `@`)
- includes PII columns only for the `owner` role

### 8.4 Files

Uploads are admin-only in v1, and there are two kinds. The agent must choose one; there's no default.

- **Public** (product and site photos): re-encoded to WebP, EXIF data (including GPS location) stripped, size and pixel limits, served from the public Spaces bucket.
- **Private** (contracts): stored in the private bucket, downloadable only by admins through short-lived signed URLs.

### 8.5 Time and slots

- Each site has one business time zone (`jig.yaml`). Everything is stored in UTC and shown in the business zone.
- A slot helper generates available times from rules like "Mon–Sat, 10:00–17:00, 30-minute slots" minus existing active bookings, with daylight saving time handled.

### 8.6 Personal data

- Fields tagged `pii:"true"` (and core PII columns) are redacted from logs and error emails.
- They're included in a customer data export and removed by a customer delete, both owner-only actions in the admin panel.
- The privacy policy page is generated from what the site actually collects: every public input struct and every PII column.

### 8.7 Mail and notifications

- **Only admins receive email:** login codes, new-submission notifications and error alerts. Customers never get email from the site.
- **Mail interface:** SMTP by default; an HTTPS API (e.g. Gmail API, Resend or Postmark) as a fallback if the host blocks SMTP ports.
- **Notifications are batched:** at most one email per type every ~10 minutes ("3 new inquiries"). They contain the type, reference codes and a link to the admin panel, **never customer-written text**, so a malicious message can't reach the owner's inbox looking like it came from their own site.
- **Error alert:** when the app recovers from a panic or returns a 500, admins get an email, rate-limited to about one per hour, with no customer data.
- **Locally,** `jig dev` prints all emails to the terminal instead of sending them.

### 8.8 SEO and accessibility defaults

- **SEO:** the framework renders title and meta tags, Open Graph tags, canonical URLs, `sitemap.xml`, `robots.txt`, and `LocalBusiness` structured data from `jig.yaml`. Agents fill in content; they don't wire it up.
- **Accessibility:** `jig check` runs axe-core on every page. Accessibility is a floor, not a compliance claim.

## 9. Security model

### 9.1 Threat model

| Threat | Main defenses |
|---|---|
| **Anonymous visitors** submitting crafted data (mass assignment, price tampering, double-booking, ID enumeration) | Public handle is insert-only (§8.1); separate input structs; server-computed values; database constraints; UUIDs and non-credential reference codes; no public record pages |
| **Bots and spam** filling the database or the owner's inbox | Per-IP and per-type rate limits, honeypot, minimum time-to-submit, size limits, batched notifications |
| **Malicious text** in submissions (stored XSS, phishing, spreadsheet formulas) | templ auto-escaping and a lint against `templ.Raw`; customer URLs shown as text; no customer text in emails; CSV escaping |
| **Compromised admin email account** | Short-lived single-use login codes; session revocation; audit log; owner can disable staff |
| **The coding agent** (mistakes, skipped checks, destructive migrations) | Security lives in the framework and the database (§9.4); recoverable deletes and pre-migration dumps (§9.3); no production database credentials on the local machine |
| **Vulnerable dependencies** | Pinned versions; `jig upgrade`; framework releases follow Go security releases |

Out of scope for v1: attacks that require agents to read customer data (no AI admin features yet), payment fraud (no payments), and customer account takeover (no accounts).

### 9.2 Guarantees

**Sessions:**
- HttpOnly, Secure, SameSite=Lax cookies
- new session ID on login
- revocable on the server
- idle and absolute timeouts

**CSRF** protection on every state-changing request, applied automatically.

**Headers:**
- HSTS, `X-Content-Type-Options: nosniff`, `Referrer-Policy`, `frame-ancestors 'none'`
- strict CSP: `script-src 'self'`, no inline scripts, no `eval`

**Admin login:** email codes that are rate-limited, single-use, expire in minutes and are compared in constant time. Responses never reveal whether an email is an admin.

**Roles:** `owner` and `staff`, checked on every admin route.

**Database roles** (created by `jig provision`):
- `jig_owner` owns the `jig` schema and runs framework migrations.
- `app_migrator` owns the `app` schema and may reference `jig` tables, but can't alter them.
- `app_runtime` is what the running site uses: data access only, no schema changes.

### 9.3 Migrations and data safety

**Order of operations on every deploy:**
1. An App Platform pre-deploy job dumps the database to the private Spaces bucket. The last ~10 dumps are kept.
2. The job runs framework migrations, then site migrations.
3. If anything fails, the deploy stops and the previous version keeps running.

**Lint on site migrations:**
- enforces the column rules in §7.3
- rejects `DROP TABLE`, `DROP COLUMN`, `TRUNCATE`, and `UPDATE` or `DELETE` without a `WHERE`

**Recoverable deletes.** To remove something, the agent runs a `jig` helper instead of writing a `DROP`:
- `jig migrate retire-column <table> <column>` generates a migration that renames the column to `zz_deleted_<date>_<column>`.
- `jig migrate retire-table <table>` moves the table into `jig_trash`.
- The site behaves as if the data is gone. A framework job permanently purges trash after 30 days.
- `jig trash list` shows what's in trash. `jig trash restore <item>` generates a migration that undoes the retire and ships like any other change, so restoring never needs production database access.
- `AGENTS.md` also tells the agent to explain the deletion to the owner in plain language and get a yes first. That's good practice, but the safety comes from recoverability.

**Testing in `jig check`:** migrations run up → down → up on a throwaway embedded Postgres, then every sqlc query is checked against the result.

**Rollback:**
- `jig rollback` redeploys a previous release. It restores code, not data or schema, and says so.
- It refuses if the older release can't work with the current schema. Each release records the schema version it needs.

### 9.4 Enforcement layers

Agents can edit any file in the site repo, and there's no mandatory human review. So each guarantee is placed in the strongest layer that can hold it:

| Strength | Layer | What lives there |
|---|---|---|
| Strongest | **Framework code and the Go type system** | Route groups, public handle, public-write primitive, CSRF, sessions, headers, rate limits, admin auth, file handling, mail |
| Strongest | **Postgres permissions and constraints** | Core schema lock, booking overlap, uniqueness, length limits |
| Strong | **Framework startup self-checks** | Refuse to start if the Jig module is `replace`d or not checksum-verified (`debug.ReadBuildInfo`), or if `jig.yaml` is invalid |
| Medium | **Dockerfile build gate** | `jig check --static` (compile, lints, migration lint, templ drift) runs in the App Platform build. A failure fails the build, so the old version keeps running. |
| Feedback | **`jig ship`, the agent's own checks, `AGENTS.md`, optional GitHub Actions** | Full checks including headless browser and accessibility; guidance to the agent |

Rule for future features: **anything security-critical must sit in one of the two strongest layers.**

## 10. Frontend

- **Pages and components** are templ. Agents have full control over markup and layout.
- **Styling** is Tailwind, built by the standalone binary.
- **Client code** is TypeScript in `web/`, bundled by embedded esbuild and served from the site's own origin. Agents can build anything client-side: multi-step wizards, galleries, maps, animations.
- **Third-party libraries:** `jig add <package>@<version>` downloads the library's ESM build into `web/vendor/` and records it in `jig.lock` with a hash. No Node.js or npm, and nothing is loaded from other domains, so the CSP stays strict.
- **Forms** that write data use the public-write primitive's form helper, which adds the CSRF token, idempotency token and honeypot automatically. Agents style the form freely.

## 11. Agent experience

- **`AGENTS.md`** (read by Claude Code, Codex and others) is the agent's instructions. A one-line `CLAUDE.md` containing `@AGENTS.md` covers older Claude Code versions. It's generated from the framework version, so instructions match the installed Jig.
- **Jig MCP server:** tools to run checks, look up framework docs for the installed version, list routes and tables, and explain errors. Agents call it instead of relying on memorized rules.
- **CLI output:** every command supports `--json` with stable error codes. In human mode, every failure ends with one sentence on what to do next.
- **Generated code:** `jig check` regenerates templ and sqlc output and fails if checked-in generated files differ, because agents often hand-edit generated code.
- **Seed data:** `jig dev` fills the local database with realistic fake orders, bookings, inquiries and products, so the owner can judge the site and admin panel at `localhost:8080`.

## 12. CLI

One binary. Each command prints what it did and, on failure, one sentence on what to do next.

| Command | What it does |
|---|---|
| `jig init <name>` | Creates a site from the starter template, asks for the business name, time zone and owner email (suggests the verified GitHub email; the person confirms or changes it), then runs `jig check`. |
| `jig dev` | Runs the site on `localhost:8080` with live reload and embedded Postgres + seed data. Generates templ code, builds CSS and TypeScript, prints emails to the terminal. |
| `jig check` | Full check: build, generated-code drift, lints, migration lint, migrations up/down/up, every page in headless Chromium, axe accessibility scan. `--static` runs everything that needs no browser or database; this is what the Dockerfile runs. |
| `jig ship` | Runs `jig check`, then commits and pushes to `main`. App Platform deploys from there. The way agents deploy. |
| `jig provision` | Creates the DigitalOcean infrastructure for the site from a fixed spec: App Platform app, managed Postgres 18 cluster and roles, Spaces buckets, env vars (including `JIG_OWNER_EMAIL`). Uses a scoped DigitalOcean token stored in the OS keychain. |
| `jig rollback` | Redeploys a previous release if it's compatible with the current schema (§9.3). |
| `jig migrate new <name>` | Creates a site migration. Also `retire-column` and `retire-table` (§9.3). |
| `jig trash list` / `jig trash restore <item>` | Shows retired data and generates a migration to bring it back. |
| `jig restore <dump>` | Restores the database from a pre-migration dump (maintainer use, with confirmation). |
| `jig add <package>@<version>` | Vendors a front-end library (§10). |
| `jig upgrade` | Bumps the Jig version, regenerates `AGENTS.md` and other generated files, runs `jig check`, and prints what changed. |
| `jig doctor` | Checks the local toolchain and config. `--prod` checks DNS, TLS and that the site responds. |

Removed from the original design:
- `deploy`: replaced by `ship` plus App Platform.
- `user add`: the owner admin is created on startup from `JIG_OWNER_EMAIL`, and staff are added in the admin panel, so no tool needs production database credentials.
- `backup`: replaced by the automatic pre-migration dumps and managed Postgres backups.
- `build`: the Dockerfile builds; `jig check --static` covers the rest.

## 13. Installation and toolchain

**Owner prerequisites:** the Claude desktop app (or another agent that runs locally) and `git`.

**Install page flow:**
1. Install the Claude desktop app.
2. Paste one prompt into Claude Code: install Jig with the given command (`curl` on macOS and Linux, PowerShell on Windows), then run `jig init`.
3. The agent does the rest and asks the owner questions in plain language.

**Self-installing toolchain:**
- On first use, `jig` downloads pinned versions of Go, the Tailwind standalone binary, Chromium and Postgres binaries into `~/.jig/`. No admin rights needed.
- `jig doctor` explains any problem.

**Windows:** supported. Needs:
- a PowerShell installer
- `.gitattributes` with `* text=auto eol=lf`, so line endings don't break the generated-code check
- Windows builds of every downloaded tool
- a `windows-latest` job in Jig's own CI

## 14. Deployment and infrastructure

**Ownership:**
- Each business owns its GitHub account and repo, DigitalOcean account and domain, and pays for them.
- The install guide covers creating these accounts.
- The setup guide adds the maintainer as a GitHub collaborator and DigitalOcean team member for support.

**Per-site infrastructure** (created by `jig provision`):

| Resource | Notes | Approx. cost |
|---|---|---|
| App Platform app | Web service built from the repo's Dockerfile, deploy on push to `main`, plus a pre-deploy job for dump + migrations | ~$5–12/mo |
| Managed PostgreSQL 18 | Smallest plan; daily backups and point-in-time recovery; roles from §9.2 | ~$15/mo |
| Spaces | Public bucket (images), private bucket (contracts, database dumps) | ~$5/mo |
| Domain | Owned by the business; the agent walks them through DNS using a guide shipped with Jig | ~$1–2/mo |

**Deploy flow:**
1. The agent runs `jig ship`: full local check, then push to `main`.
2. App Platform builds the Dockerfile, which runs `jig check --static`.
3. The pre-deploy job dumps the database, then runs migrations.
4. The new version takes traffic.

A failure at any step leaves the previous version running.

**Secrets:**
- Production secrets (database URL, Spaces keys, SMTP credentials) live only in App Platform's encrypted environment variables.
- The DigitalOcean token used by `jig provision` and `jig rollback` lives in the OS keychain.
- Jig provides no command that copies production data to the local machine, and `AGENTS.md` tells agents never to connect to the production database.

**GitHub plan:** private repos on GitHub Free have no branch protection. That's accepted: the Dockerfile gate is the deploy gate, and GitHub Actions is optional feedback.

## 15. Operations and support

- **Support:** owners contact the maintainer, who has collaborator and team access.
- **Error email** to admins on panics and 500 errors (§8.7). No other monitoring in v1.
- **Logs** stay in App Platform's built-in logs, with PII redacted. No log forwarding in v1.
- **Health:** a health check endpoint for App Platform, graceful shutdown, and small database connection pools (the smallest managed Postgres allows few connections).

## 16. Versioning and license

- **Semantic versioning** from day 1. Jig stays on `0.x` until the core schema has proven itself on the first sites.
- **Breaking changes** explicitly include changes to core table structure and to primitive signatures. Breaking releases ship upgrade notes written for agents, which `jig upgrade` surfaces.
- **License:** the framework is Apache 2.0. The starter template ships without a license file, and `jig init` adds none to sites.

## 17. Validation plan

1. **Rebuild hiddenstonepalace.com with Jig, by prompting only.** The maintainer acts as a non-developer, reading code only to observe. Every intervention goes into an intervention log: agent got stuck, used the wrong primitive, wrote insecure code that passed checks, or hit confusing output. Any "I read the code and saw X" finding is especially valuable. Success means the same or a better site, with feature parity:
   - public pages
   - the multi-step tour request
   - the vendor directory
   - admin management of tours and events
   - contract uploads
2. **Break it:**
   - mass-assign `status`
   - submit the same slot twice at the same time
   - enumerate IDs and reference codes
   - flood the forms
   - put spreadsheet formulas and HTML in notes, then export CSV
   - check that notifications contain no customer text
   - try to alter a core table from a site migration
3. **Family test:** a family member makes 3–5 real changes to the rebuilt site with no help.
4. Then onboard the florist and the three new businesses.

## 18. Open questions and spikes

| # | Question | How to resolve |
|---|---|---|
| 1 | Can a brand-new DigitalOcean account send SMTP from App Platform, or are ports blocked as on Droplets? | Test during the rebuild; HTTPS mail fallback if blocked |
| 2 | Does DigitalOcean managed Postgres offer version 18 in the chosen region? | Check during first provision |
| 3 | Can the `jig_owner` / `app_migrator` / `app_runtime` role split be set up with DigitalOcean's admin user (not a superuser)? Could an event trigger additionally block `DROP` for `app_migrator`? | Spike on a test cluster |
| 4 | Which header does App Platform use for the real client IP? | Check the docs and test; rate limiting depends on it |
| 5 | Exact columns of each core table, especially `bookings` resources and `products` | Design during the rebuild; must settle before `1.0` |
| 6 | Is the "Jig" name free enough (GitHub, pkg.go.dev, domains, trademarks)? | Search before making the repo public |
| 7 | Does the in-process trash purge (with a Postgres advisory lock) suffice, or is an App Platform scheduled job needed? | Decide during implementation |

## 19. Future

- **Online payments** via Stripe Checkout (hosted page, so card data never touches the site). Fills the reserved `payment_status`.
- **AI assistant in the admin panel** with a read-only role, never with deploy or write access, since customer text can contain prompt injection.
- **Error triage by an agent,** always ending in a change the owner approves, never a live fix.
- **Customer-facing emails** (confirmations), with per-recipient rate limits and no echoed free text.
- **Analytics** (privacy-friendly page views) in the admin panel.
- **Monitoring,** log forwarding, and automated dependency updates.
- **A generic `submissions` core type** for public forms that aren't orders, bookings or inquiries.
