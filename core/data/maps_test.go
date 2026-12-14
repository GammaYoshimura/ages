package data_test

import (
	"os"
	"strings"
	"testing"
	"testing/fstest"

	"edades/core/data"
)

func TestValidarMapas(t *testing.T) {
	definitions := mapValidationDefinitions()
	count, err := data.ValidateMaps(mapValidationFS(t, validMapV1), definitions)
	if err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("mapas validados = %d, se esperaba 1", count)
	}
}

func TestValidarDocumentoDeMapaParaExportar(t *testing.T) {
	if err := data.ValidateMapDocument(mapValidationFS(t, validMapV1), "prueba.json", []byte(validMapV1), mapValidationDefinitions()); err != nil {
		t.Fatal(err)
	}
	invalid := strings.Replace(validMapV1, "unidad-ficticia-a", "unidad-ausente", 1)
	err := data.ValidateMapDocument(mapValidationFS(t, invalid), "prueba.json", []byte(invalid), mapValidationDefinitions())
	if err == nil || !strings.Contains(err.Error(), "ID de catálogo desconocido") {
		t.Fatalf("no se rechazó la referencia inválida: %v", err)
	}
}

func TestValidarBorradorConTerrenoSinPintar(t *testing.T) {
	draft := strings.Replace(validMapV1, `"terrenos":[["terreno-ficticio-a","terreno-ficticio-a"]]`, `"terrenos":[["terreno-ficticio-a",null]]`, 1)
	count, err := data.ValidateMaps(mapValidationFS(t, draft), mapValidationDefinitions())
	if err != nil || count != 1 {
		t.Fatalf("borrador vacío rechazado: mapas=%d error=%v", count, err)
	}
}

func TestValidarMapasInformaReferenciasDimensionesYPosiciones(t *testing.T) {
	tests := []struct {
		name    string
		mapJSON string
		want    string
	}{
		{"terreno desconocido", strings.Replace(validMapV1, "terreno-ficticio-a", "terreno-ausente", 1), "terreno desconocido \"terreno-ausente\" en (0,0)"},
		{"recurso desconocido", strings.Replace(validMapV1, "recurso-ficticio-a", "recurso-ausente", 1), "recurso desconocido \"recurso-ausente\" en (1,0)"},
		{"fila irregular de recursos", strings.Replace(validMapV1, `["terreno-ficticio-a","terreno-ficticio-a"]`, `["terreno-ficticio-a"]`, 1), "fila 0 de recursos tiene 2 casillas, se esperaban 1"},
		{"posición fuera del mapa", strings.Replace(validMapV1, `"x":0,"y":0`, `"x":4,"y":0`, 1), "colocación inicial 0 fuera del mapa en {4 0}"},
		{"tipo de metadatos desconocido", strings.Replace(validMapV1, `"tipo":"historia"`, `"tipo":"otro"`, 1), "no cumple el esquema"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := data.ValidateMaps(mapValidationFS(t, test.mapJSON), mapValidationDefinitions())
			if err == nil || !strings.Contains(err.Error(), "mapas/prueba.json") || !strings.Contains(err.Error(), test.want) {
				t.Fatalf("se esperaba %q y ruta del mapa, se obtuvo %v", test.want, err)
			}
		})
	}
}

const validMapV1 = `{"version":1,"metadatos":{"id":"mapa-prueba","tipo":"historia","nombre":"Mapa prueba"},"terrenos":[["terreno-ficticio-a","terreno-ficticio-a"]],"recursos":[[null,{"tipo":"recurso-ficticio-a","cantidad":2}]],"colocacionesIniciales":[{"jugador":1,"tipo":"unidad","idCatalogo":"unidad-ficticia-a","posicion":{"x":0,"y":0}}]}`

func mapValidationDefinitions() data.Definitions {
	return data.Definitions{
		Terrains:  []data.TerrainType{{ID: "terreno-ficticio-a"}},
		Resources: []data.ResourceType{{ID: "recurso-ficticio-a"}},
		Units:     []data.UnitType{{ID: "unidad-ficticia-a"}},
		Buildings: []data.BuildingType{{ID: "edificio-ficticio-a"}},
	}
}

func mapValidationFS(t *testing.T, mapJSON string) fstest.MapFS {
	t.Helper()
	schema, err := os.ReadFile("../../data/schemas/mapa.schema.json")
	if err != nil {
		t.Fatal(err)
	}
	return fstest.MapFS{
		"schemas/mapa.schema.json": {Data: schema},
		"mapas/prueba.json":        {Data: []byte(mapJSON)},
	}
}
