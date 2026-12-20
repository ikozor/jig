package jig

import "runtime/debug"

// ModulePath is the import path of the Jig framework module.
const ModulePath = "github.com/ikozor/jig"

// ToolProtocol is the version of the JSON contract between the jig CLI and
// the tool command in this module. Bump it on any breaking change to the
// tool's commands or output.
const ToolProtocol = 1

// Version reports the version of the Jig framework module in the running
// binary, as recorded by the Go toolchain. It returns "unknown" when build
// information is unavailable.
func Version() string {
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return "unknown"
	}
	if info.Main.Path == ModulePath {
		return info.Main.Version
	}
	for _, dep := range info.Deps {
		if dep.Path == ModulePath {
			return dep.Version
		}
	}
	return "unknown"
}
