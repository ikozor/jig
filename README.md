# Jig

A Go web framework that lets non-developers build secure small-business
websites with AI agents. See [DESIGN.md](DESIGN.md).

Status: early development. Nothing is usable yet.

## Repository layout

This repo holds three Go modules, each released and versioned on its own:

| Module | Directory | What it is | Release tag |
|---|---|---|---|
| `github.com/ikozor/jig` | `.` | The framework that sites import, plus `tool/`, `docs/` and `starter/` | `v0.0.0` |
| `github.com/ikozor/jig/cli` | `cli/` | The `jig` CLI | `cli/v0.0.0` |
| `github.com/ikozor/jig/mcp` | `mcp/` | The Jig MCP server | `mcp/v0.0.0` |

- Site code can import only the framework's root package and its public
  subpackages: `public`, `admin`, `core`, `ui`, `slots`, `files`. Everything
  else is under `internal/`.
- Anything tied to a framework version lives in the framework module: docs,
  the starter template, migrations, lints. The CLI and MCP server use the copy
  from the framework version a site pins. They read files from the module cache
  and run checks with `go run github.com/ikozor/jig/tool`.
- The CLI and MCP server never import framework code; CI enforces this. They
  talk to each other through `--json` output, and each side reports a protocol
  number so mismatches are caught.

## Development

`go.work` ties the modules together locally:

```sh
go build ./... ./cli/... ./mcp/...
go run ./cli/cmd/jig help
go run ./tool version --json
```

CI also builds each module with `GOWORK=off`, so none can depend on unreleased
changes in another.

## License

The framework is Apache 2.0 (see [LICENSE](LICENSE)).
