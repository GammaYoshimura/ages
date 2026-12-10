package data_test

import (
	"path/filepath"
	"testing"
)

func TestEsqueletoValida(t *testing.T) {
	validateCatalogs(t, "../../data")
}

func TestFixturesValidan(t *testing.T) {
	validateCatalogs(t, "../testdata")
}

func validateCatalogs(t *testing.T, directory string) {
	t.Helper()
	for _, catalog := range catalogNames {
		t.Run(catalog, func(t *testing.T) {
			schema := compileSchema(t, catalog)
			catalogJSON := readJSONFile(t, filepath.Join(directory, catalog+".json"))
			if err := schema.Validate(catalogJSON); err != nil {
				t.Fatal(err)
			}
		})
	}
}
