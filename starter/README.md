# Starter template

What `jig init` copies into a new site. The `jig` CLI reads it from the Go
module cache for the Jig version the new site will pin.

Files ending in `.tmpl` are rendered with Go's `text/template` and lose the
suffix. **Every Go file here must end in `.go.tmpl`.** A plain `.go` file would
be compiled as part of the framework module, and this directory must never get
its own `go.mod`, because that would drop it from the framework's module zip.

This README is not copied into sites.
