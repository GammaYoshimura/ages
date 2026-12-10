package data

import (
	"fmt"
	"io/fs"
	"maps"
	"slices"
	"strconv"
	"strings"
)

// LoadRelease exige que todos los catálogos estén completos y libres de valores nulos.
func LoadRelease(dir fs.FS) (Definitions, error) {
	definitions, err := Load(dir)
	if err != nil {
		return Definitions{}, err
	}
	if len(definitions.Pending) != 0 {
		return Definitions{}, fmt.Errorf("datos pendientes en %s", strings.Join(definitions.Pending, ", "))
	}
	return definitions, nil
}

var jsonPointerToken = strings.NewReplacer("~", "~0", "/", "~1")

func appendNullPaths(paths []string, document any, path string) []string {
	switch value := document.(type) {
	case nil:
		paths = append(paths, path)
	case []any:
		for index, child := range value {
			paths = appendNullPaths(paths, child, path+"/"+strconv.Itoa(index))
		}
	case map[string]any:
		for _, key := range slices.Sorted(maps.Keys(value)) {
			paths = appendNullPaths(paths, value[key], path+"/"+jsonPointerToken.Replace(key))
		}
	}
	return paths
}
