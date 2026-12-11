package data_test

import (
	"os"
	"path/filepath"
	"strings"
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

func TestEsquemaMapaV1(t *testing.T) {
	schema := compileSchema(t, "mapa")
	valid, err := jsonschema.UnmarshalJSON(strings.NewReader(`{"version":1,"metadatos":{"id":"mapa-prueba","tipo":"partida","nombre":"Mapa de prueba"},"terrenos":[["terreno-ficticio"]],"recursos":[[null]],"colocacionesIniciales":[{"jugador":1,"tipo":"unidad","idCatalogo":"unidad-ficticia","posicion":{"x":0,"y":0}}]}`))
	if err != nil {
		t.Fatal(err)
	}
	if err := schema.Validate(valid); err != nil {
		t.Fatalf("el mapa válido no cumple el esquema: %v", err)
	}
	draft, err := jsonschema.UnmarshalJSON(strings.NewReader(`{"version":1,"metadatos":{"id":"mapa-borrador","tipo":"partida","nombre":"Borrador"},"terrenos":[[null]],"recursos":[[null]]}`))
	if err != nil {
		t.Fatal(err)
	}
	if err := schema.Validate(draft); err != nil {
		t.Fatalf("el borrador con terreno sin pintar no cumple el esquema: %v", err)
	}
	invalid, err := jsonschema.UnmarshalJSON(strings.NewReader(`{"version":2,"metadatos":{"id":"mapa-prueba","tipo":"otro","nombre":"Mapa"},"terrenos":[["terreno-ficticio"]]}`))
	if err != nil {
		t.Fatal(err)
	}
	if err := schema.Validate(invalid); err == nil {
		t.Fatal("el esquema aceptó una versión o tipo de mapa no válido")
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
