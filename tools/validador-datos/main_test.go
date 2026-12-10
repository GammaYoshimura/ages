package main

import (
	"strings"
	"testing"
)

func TestCLIValidador(t *testing.T) {
	var output, warnings strings.Builder
	code := run([]string{"-directorio", "../../data"}, &output, &warnings)
	if code != 0 || !strings.Contains(output.String(), "catálogos validados") {
		t.Fatalf("código %d, salida %q, avisos %q", code, output.String(), warnings.String())
	}

	output.Reset()
	warnings.Reset()
	code = run([]string{"-directorio", t.TempDir(), "-release"}, &output, &warnings)
	if code != 1 || !strings.Contains(warnings.String(), "terrenos.json") || output.Len() != 0 {
		t.Fatalf("código %d, salida %q, error %q", code, output.String(), warnings.String())
	}
}
