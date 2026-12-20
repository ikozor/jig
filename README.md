# Jig

A Go web framework that lets non-developers build secure small-business
websites with AI agents. See [DESIGN.md](DESIGN.md).

Status: early development. Nothing is usable yet.

## Repository layout

The framework is the Go module `github.com/ikozor/jig`, released with tags
like `v0.0.0`.

- Site code can import only the framework's root package and its public
  subpackages: `public`, `admin`, `core`, `ui`, `slots`, `files`. Everything
  else is under `internal/`.
- `examples/venue/` is an example site in its own module, used to try the API
  the way an agent would write it.

The CLI and MCP server will be separate modules in this repo (`cli/`, `mcp/`),
released with tags like `cli/v0.0.0` and `mcp/v0.0.0`.

## Development

`go.work` ties the framework and the example site together locally:

```sh
go build ./... ./examples/venue/...
go test ./...
go run ./examples/venue
```

## License

The framework is Apache 2.0 (see [LICENSE](LICENSE)).
