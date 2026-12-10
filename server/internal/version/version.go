// Package version expone la versión que Go registra en el binario.
package version

import "runtime/debug"

func String() string {
	info, ok := debug.ReadBuildInfo()
	if !ok || info.Main.Version == "" {
		return "(devel)"
	}
	return info.Main.Version
}
