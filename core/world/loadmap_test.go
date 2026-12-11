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
