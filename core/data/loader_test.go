package data_test

import (
	"errors"
	"io/fs"
	"os"
	"strings"
	"testing"
	"testing/fstest"

	"edades/core/data"
)

func TestLoadFixtures(t *testing.T) {
	definitions, err := data.Load(os.DirFS("../testdata"))
	if err != nil {
		t.Fatal(err)
	}
	if len(definitions.Terrains) != 3 || len(definitions.Resources) != 1 || len(definitions.Units) != 2 ||
		len(definitions.Buildings) != 1 || len(definitions.Ages) != 1 || len(definitions.Technologies) != 1 {
		t.Fatalf("catálogos de prueba inesperados: %+v", definitions)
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
	dir := fstest.MapFS{
		"terrenos.json": {Data: []byte(`{"completo":false,"terrenos":[]}`)},
	}
	definitions, err := data.Load(dir)
	if !errors.Is(err, fs.ErrNotExist) || !strings.Contains(err.Error(), "recursos.json") {
		t.Fatalf("se esperaba el error por recursos.json ausente, se obtuvo %v", err)
	}
	if definitions.Complete != nil {
		t.Fatal("se devolvieron catálogos parciales")
	}
}
