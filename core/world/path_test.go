package world_test

import (
	"reflect"
	"testing"

	"edades/core/model"
	"edades/core/world"
)

func TestPathEmpates(t *testing.T) {
	grid, err := world.NewGrid(2, 2)
	if err != nil {
		t.Fatal(err)
	}
	for y := range grid {
		for x := range grid[y] {
			grid[y][x].Terrain = model.Terrain{Type: "terreno-ficticio-a", MovementCost: 1, Passable: true}
		}
	}
	want := []model.Pos{{}, {X: 1}, {X: 1, Y: 1}}
	for range 10 {
		path, cost, err := world.Path(grid, model.Pos{}, model.Pos{X: 1, Y: 1}, 2, world.FourDirections, nil)
		if err != nil {
			t.Fatal(err)
		}
		if cost != 2 || !reflect.DeepEqual(path, want) {
			t.Fatalf("camino = %v, coste = %d, se esperaba %v con coste 2", path, cost, want)
		}
	}
}

func TestPathRechazaDestinoInalcanzable(t *testing.T) {
	grid, err := world.NewGrid(2, 1)
	if err != nil {
		t.Fatal(err)
	}
	grid[0][0].Terrain = model.Terrain{Type: "terreno-ficticio-a", MovementCost: 1, Passable: true}
	grid[0][1].Terrain = model.Terrain{Type: "terreno-ficticio-c"}
	if _, _, err := world.Path(grid, model.Pos{}, model.Pos{X: 1}, 1, world.FourDirections, nil); err == nil {
		t.Fatal("se esperaba rechazar el destino inalcanzable")
	}
}
