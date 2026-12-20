# Jig API design: working notes

Temporary working doc for designing the API that agents use in site code.
Delete it once the decisions have moved into the code and DESIGN.md.

## Approach

- For each section, write stub signatures in the real packages and use them
  from `examples/venue/`, a cut-down Hidden Palace that must compile in CI.
  If a section reads awkwardly there, it will read awkwardly to agents too.
- Use concrete types with unexported fields for everything site code touches.
  No Go interfaces in the public API: a type assertion can widen an interface,
  so a public handle could be turned into a writable one. Interfaces are fine
  inside the framework where implementations swap (mailer, storage, clock).
- Order: sections 1 and 2 first (every other section uses the handler shape),
  then 3–5, then 6–8, then 9.

## Sections

| # | Section | Packages | Status |
|---|---|---|---|
| 1 | Site bootstrap and registration | `jig` | Stubbed |
| 2 | Routes and the handler shape | `public`, `admin` | Partly decided |
| 3 | Public reads | `public` | Not started |
| 4 | Public writes: the submit primitive | `public`, `internal/submit` | Not started |
| 5 | Forms and UI helpers | `ui` | Not started |
| 6 | Admin handlers and data | `admin` | Not started |
| 7 | Admin resources | `admin` | Not started |
| 8 | Data model conventions | `core`, site `migrations/app/`, `queries/` | Not started |
| 9 | Smaller packages | `files`, `slots`, config access | Not started |

---

## 1. Site bootstrap and registration

*Packages: `jig` (`jig.go`)*

How a site's `main` hands everything to the framework. Goal: one obvious place
to wire things up, so agents never have to guess.

Decided (API in `jig.go`, logic in `internal/setup`; used by `examples/venue/`):
- [x] **A builder.** `site := jig.New(files)`, one method call per registration,
      then `site.Run()`. Chosen over a struct of callbacks (grows awkwardly, a
      forgotten field silently does nothing) and generated registration (too
      magic for agents to debug).
- [x] **One `app.Register(site *jig.Site)`** in each site's `app/` package
      holds every registration. `main.go` only embeds files and calls it.
- [x] **Files:** `jig.New` takes an `fs.FS` that must contain `jig.yaml`
      (embedded with `//go:embed`). More files (migrations, assets) come later.
- [x] **Scope for now: routes only** (`site.Public`, `site.Admin`). Admin
      resources, extensions and queries will be new builder methods.
- [x] **Patterns** are Go `http.ServeMux` patterns and must name a method
      (GET, POST, PUT, PATCH, DELETE), so every route says whether it changes
      state. No hosts.
- [x] **Admin routes are served under `/admin`** automatically. Public routes
      can't use `/admin` or the framework's paths (`/robots.txt`,
      `/sitemap.xml`, `/healthz`, `/_jig/`).
- [x] **Owner-only** admin routes take `admin.OwnerOnly`. Site code can't make
      new route options (the option type is internal).
- [x] **Errors are collected:** registration methods only record, and `Run`
      returns every problem at once as a `*jig.SetupError`. Each problem names
      the site's file and line. The one exception is registering after `Run`,
      which panics, because it can only happen while the site is serving.

## 2. Routes and the handler shape

*Packages: `public`, `admin`*

Everything else depends on this, so decide it first.

Decided:
- [x] **Handlers take a context for their group:** `func(c *public.Ctx) error`
      and `func(c *admin.Ctx) error`. No raw `http.ResponseWriter` (so agents
      can't overwrite security headers or set cookies) and no raw
      `*http.Request` (so they can't read form values around the limits).
      Two types instead of one `jig.Ctx` keep "public can only insert" a
      compile-time guarantee.
- [x] Shared request and response methods come from `internal/reqctx.Base`,
      embedded through an unexported alias. Data methods go directly on each
      `Ctx` (sections 3, 4, 6); there is no separate `Handle` type.
- [x] A returned error means a server error: 500 page and error alert.

- [x] **`Ctx` stays barebones.** Methods are added only when the example site
      needs them. Current stubs: `Context`, `Param`, `Query`, `Text`,
      `Render`, `Redirect`, `NotFound`.
- [x] **Rendering:** `c.Render(status, component)` takes a `templ.Component`.
- [x] **Static files are served by the framework only.** Sites never register
      static routes. Files live in `web/static/` and are served under `/_jig/`.

Still open:
- [ ] How templates link to static files (e.g. a `ui.Asset` helper returning a
      content-hashed URL).
- [ ] Where built CSS and JavaScript go.
- [ ] How the static files reach the framework (likely the same `//go:embed`
      as `jig.yaml`).
- [ ] Refusing or locking down risky file types in `web/static/` (later).
- [ ] How a handler returns a validation error (with section 4).

## 3. Public reads

*Package: `public`*

What `public.Handle` can read.

Decisions:
- [ ] Built-in core reads: active products, product by slug, open booking slots.
- [ ] `-- @public` app queries. sqlc's code takes a `DBTX` that can run any SQL,
      so public handlers must never get the raw connection. Needs a framework
      code generator that turns each `@public` SELECT into a method public
      handlers can call.
- [ ] How that generated code is exposed: `h.App().ListVendors(ctx)`, or a
      generated wrapper type?

## 4. Public writes: the submit primitive

*Packages: `public`, implementation in `internal/submit`*

The center of the security model (DESIGN §8.2).

Decisions:
- [ ] Input structs: validation and max lengths via struct tags or a
      `Validate()` method; how a field is marked PII.
- [ ] One generic `public.Submit[In]`, or one per type (`SubmitOrder`,
      `SubmitBooking`, `SubmitInquiry`)? Per-type is probably clearer, since an
      order's input (item lines) differs from a booking's (resource plus time
      range).
- [ ] Extension builder: an insert-only transaction for its one extension row,
      plus the new core record's ID.
- [ ] Results: the reference code, and per-field validation errors for the form.
- [ ] A double submit with the same idempotency token returns the first result,
      not an error.

## 5. Forms and UI helpers

*Package: `ui`*

Tied closely to section 4; design them together.

Decisions:
- [ ] `ui.Form`: adds CSRF, idempotency and honeypot fields while the agent
      styles the form freely.
- [ ] Showing validation errors in forms.
- [ ] Multi-step wizards (the tour request): client-side steps, one final submit.
- [ ] Page plumbing: SEO head tags, CSS and JavaScript links, layout convention.

## 6. Admin handlers and data

*Package: `admin`*

What `admin.Handle` exposes.

Decisions:
- [ ] Site queries: full sqlc queries over the `app` schema.
- [ ] Core records change only through framework methods (`ChangeStatus`,
      `UpdateNotes`, …), so every change is validated against `jig.yaml` and
      written to the audit log. No raw SQL on core rows.
- [ ] Role checks inside a handler; owner-only methods on the handle?

## 7. Admin resources

*Package: `admin`*

The built-in screens.

Decisions:
- [ ] Registering a standalone table (vendors) to get list, detail, edit and CSV
      export screens. What it must describe: columns, labels, search fields?
- [ ] Showing extension fields (`app.event_details`) on the core record's detail
      page.
- [ ] Adding a custom admin page next to the built-in screens.

## 8. Data model conventions

*Packages: `core`, site `migrations/app/` and `queries/`*

Not Go APIs, but agents write against them constantly. Much of this is already
in DESIGN.md §7; the work is turning it into exact conventions.

Decisions:
- [ ] Read-only core types (`Order`, `Booking`, …) in `core`.
- [ ] Site code refers to statuses by meaning (`core.StatusNew`), never by
      display name.
- [ ] How extension tables link to core tables.
- [ ] Naming conventions for site migrations and queries.
- [ ] How PII columns are marked in SQL.

## 9. Smaller packages

*Packages: `files`, `slots`, config access*

Can wait until the core sections have settled.

Decisions:
- [ ] Choosing Public or Private per upload, and attaching it to a record.
- [ ] Slot rules and querying open slots.
- [ ] Reading business details (name, time zone) from `jig.yaml` in templates.
