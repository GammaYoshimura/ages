package data_test

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"

	"edades/core/data"
)

func TestLoadFixtures(t *testing.T) {
	definitions, err := data.Load(fixtureFS(t))
	if err != nil {
		t.Fatal(err)
	}
	if len(definitions.Terrains) != 3 || len(definitions.Resources) != 1 || len(definitions.Units) != 2 ||
		len(definitions.Buildings) != 1 || len(definitions.Ages) != 1 || len(definitions.Technologies) != 1 {
		t.Fatalf("catálogos de prueba inesperados: %+v", definitions)
	}
	if definitions.Units[0].BaseDamage == nil || *definitions.Units[0].BaseDamage != 4 {
		t.Fatalf("daño base sintético no cargado: %+v", definitions.Units[0])
	}
	blocked := definitions.Terrains[2]
	if blocked.Passable == nil || *blocked.Passable {
		t.Fatalf("terreno ficticio bloqueado inesperado: %+v", blocked)
	}
	multiplier := definitions.Advantages["unidad-ficticia-a"]["unidad-ficticia-b"]
	if multiplier == nil || *multiplier != 1.5 {
		t.Fatalf("matriz de ventajas ficticia inesperada: %+v", definitions.Advantages)
	}
	for _, catalog := range catalogNames {
		if !definitions.Complete[catalog] {
			t.Errorf("el catálogo ficticio %s debería estar completo", catalog)
		}
	}
}

func TestLoadRechazaArchivoAusente(t *testing.T) {
	dir := fixtureFS(t)
	delete(dir, "recursos.json")
	definitions, err := data.Load(dir)
	if !errors.Is(err, fs.ErrNotExist) || !strings.Contains(err.Error(), "recursos.json") {
		t.Fatalf("se esperaba el error por recursos.json ausente, se obtuvo %v", err)
	}
	if definitions.Complete != nil {
		t.Fatal("se devolvieron catálogos parciales")
	}
}

func fixtureFS(t *testing.T) fstest.MapFS {
	t.Helper()
	dir := make(fstest.MapFS)
	for _, catalog := range catalogNames {
		for path, source := range map[string]string{
			catalog + ".json":                     filepath.Join("..", "testdata", catalog+".json"),
			"schemas/" + catalog + ".schema.json": filepath.Join(schemaDir, catalog+".schema.json"),
		} {
			content, err := os.ReadFile(source)
			if err != nil {
				t.Fatal(err)
			}
			dir[path] = &fstest.MapFile{Data: content}
		}
	}
	return dir
}
