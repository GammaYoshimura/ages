package world_test

import (
	"io/fs"
	"os"
	"strings"
	"testing"
	"testing/fstest"

	"edades/core/model"
	"edades/core/world"
)

func TestCargarMapa(t *testing.T) {
	terrains := map[string]model.Terrain{
		"terreno-ficticio-a": {Type: "terreno-ficticio-a", MovementCost: 1, Passable: true},
		"terreno-ficticio-b": {Type: "terreno-ficticio-b", MovementCost: 3, Passable: true, DefenseBonus: 0.25},
		"terreno-ficticio-c": {Type: "terreno-ficticio-c"},
	}
	mapFS, err := fs.Sub(os.DirFS("../testdata"), "mapas")
	if err != nil {
		t.Fatal(err)
	}
	grid, err := world.LoadMap(mapFS, "escenario-ficticio.json", terrains)
	if err != nil {
		t.Fatal(err)
	}
	if len(grid) != 2 || len(grid[0]) != 3 || len(grid[1]) != 3 {
		t.Fatalf("dimensiones = %dx%d, se esperaba 3x2", len(grid[0]), len(grid))
	}
	if got := grid[0][1].Terrain; got != terrains["terreno-ficticio-b"] {
		t.Errorf("terreno en (1,0) = %+v, se esperaba %+v", got, terrains["terreno-ficticio-b"])
	}
	if got := grid[1][2].Terrain; got != terrains["terreno-ficticio-c"] {
		t.Errorf("terreno en (2,1) = %+v, se esperaba %+v", got, terrains["terreno-ficticio-c"])
	}
	if got := grid[0][1].Resource; got == nil || got.Type != "recurso-ficticio-a" || got.Amount != 3 {
		t.Errorf("recurso en (1,0) = %+v, se esperaba el recurso sintético con cantidad 3", got)
	}
}

func TestCargarDocumentoMapaVersionado(t *testing.T) {
	encoded := `{"version":1,"metadatos":{"id":"bosque-prueba","tipo":"historia","nombre":"Bosque de prueba","descripcion":"escenario ficticio"},"terrenos":[["terreno-ficticio-a","terreno-ficticio-a"]],"recursos":[[null,{"tipo":"recurso-ficticio-a","cantidad":2}]],"colocacionesIniciales":[{"jugador":1,"tipo":"unidad","idCatalogo":"unidad-ficticia-a","posicion":{"x":0,"y":0}}]}`
	terrains := map[string]model.Terrain{"terreno-ficticio-a": {Type: "terreno-ficticio-a"}}
	document, err := world.LoadMapDocument(fstest.MapFS{"mapa.json": {Data: []byte(encoded)}}, "mapa.json", terrains)
	if err != nil {
		t.Fatal(err)
	}
	if document.Version != 1 || document.Metadata == nil || document.Metadata.Type != "historia" || document.Metadata.ID != "bosque-prueba" {
		t.Fatalf("metadatos cargados = %+v, versión %d", document.Metadata, document.Version)
	}
	if len(document.InitialPlacements) != 1 || document.InitialPlacements[0].CatalogID != "unidad-ficticia-a" || document.InitialPlacements[0].Position != (model.Pos{X: 0, Y: 0}) {
		t.Fatalf("colocaciones iniciales cargadas = %+v", document.InitialPlacements)
	}
	if got := document.Grid[0][1].Resource; got == nil || got.Amount != 2 {
		t.Fatalf("recurso del mapa = %+v", got)
	}
}

func TestCasillaSinTerrenoSoloSeAdmiteEnDocumentoEditable(t *testing.T) {
	encoded := `{"version":1,"metadatos":{"id":"mapa-borrador","tipo":"partida","nombre":"Borrador"},"terrenos":[[null,"terreno-ficticio-a"]]}`
	terrains := map[string]model.Terrain{"terreno-ficticio-a": {Type: "terreno-ficticio-a"}}
	directory := fstest.MapFS{"mapa.json": {Data: []byte(encoded)}}
	document, err := world.LoadMapDocument(directory, "mapa.json", terrains)
	if err != nil {
		t.Fatal(err)
	}
	if document.Grid[0][0].Terrain.Type != "" {
		t.Fatalf("casilla sin pintar tiene terreno %+v", document.Grid[0][0].Terrain)
	}
	if _, err := world.LoadMap(directory, "mapa.json", terrains); err == nil || !strings.Contains(err.Error(), "falta pintar terreno en (0,0)") {
		t.Fatalf("el mapa de partida debía rechazar la casilla sin terreno, error = %v", err)
	}
}

func TestCargarMapaRechazaEntradaInvalida(t *testing.T) {
	terrains := map[string]model.Terrain{"terreno-ficticio-a": {Type: "terreno-ficticio-a"}}
	for _, test := range []struct {
		name string
		data string
		want string
	}{
		{"fila irregular", `{"terrenos":[["terreno-ficticio-a"],["terreno-ficticio-a","terreno-ficticio-a"]]}`, "fila 1"},
		{"terreno desconocido", `{"terrenos":[["terreno-ausente"]]}`, "terreno desconocido"},
		{"campo inesperado", `{"terrenos":[["terreno-ficticio-a"]],"unidades":[]}`, "unknown field"},
		{"filas de recursos desalineadas", `{"terrenos":[["terreno-ficticio-a"]],"recursos":[[],[]]}`, "recursos tiene 2 filas"},
		{"matriz de recursos vacía", `{"terrenos":[["terreno-ficticio-a"]],"recursos":[]}`, "recursos tiene 0 filas"},
		{"fila de recursos irregular", `{"terrenos":[["terreno-ficticio-a"]],"recursos":[[{"tipo":"recurso-ficticio","cantidad":1},null]]}`, "fila 0 de recursos"},
		{"recurso sin cantidad positiva", `{"terrenos":[["terreno-ficticio-a"]],"recursos":[[{"tipo":"recurso-ficticio","cantidad":0}]]}`, "recurso no válido"},
	} {
		t.Run(test.name, func(t *testing.T) {
			_, err := world.LoadMap(fstest.MapFS{"mapa.json": {Data: []byte(test.data)}}, "mapa.json", terrains)
			if err == nil || !strings.Contains(err.Error(), test.want) {
				t.Fatalf("se esperaba %q, se obtuvo %v", test.want, err)
			}
		})
	}
}
