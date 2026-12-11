package data_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/santhosh-tekuri/jsonschema/v6"
)

var catalogNames = [...]string{"terrenos", "recursos", "unidades", "edificios", "edades", "tecnologias", "ventajas", "combate"}

const schemaDir = "../../data/schemas"

func TestSchemasValidos(t *testing.T) {
	for _, catalog := range catalogNames {
		t.Run(catalog, func(t *testing.T) {
			compileSchema(t, catalog)
		})
	}
}

func compileSchema(t *testing.T, catalog string) *jsonschema.Schema {
	t.Helper()
	path := filepath.Join(schemaDir, catalog+".schema.json")
	doc := readJSONFile(t, path)
	compiler := jsonschema.NewCompiler()
	compiler.DefaultDraft(jsonschema.Draft2020)
	if err := compiler.AddResource(path, doc); err != nil {
		t.Fatal(err)
	}
	schema, err := compiler.Compile(path)
	if err != nil {
		t.Fatal(err)
	}
	return schema
}

func readJSONFile(t *testing.T, path string) any {
	t.Helper()
	file, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := file.Close(); err != nil {
			t.Error(err)
		}
	})
	doc, err := jsonschema.UnmarshalJSON(file)
	if err != nil {
		t.Fatal(err)
	}
	return doc
}
