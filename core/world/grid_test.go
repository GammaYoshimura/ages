package world_test

import (
	"testing"

	"edades/core/model"
	"edades/core/world"
)

func TestGridLimites(t *testing.T) {
	grid, err := world.NewGrid(3, 2)
	if err != nil {
		t.Fatal(err)
	}
	for _, position := range []model.Pos{{}, {X: 2}, {Y: 1}, {X: 2, Y: 1}} {
		tile, ok := grid.At(position)
		if !grid.InBounds(position) || !ok || tile != &grid[position.Y][position.X] {
			t.Errorf("no se obtuvo la casilla correcta en %v", position)
		}
	}
	for _, position := range []model.Pos{{X: -1}, {Y: -1}, {X: 3}, {Y: 2}} {
		if tile, ok := grid.At(position); grid.InBounds(position) || ok || tile != nil {
			t.Errorf("se obtuvo una casilla fuera de los límites en %v", position)
		}
	}
	var empty world.Grid
	if tile, ok := empty.At(model.Pos{}); ok || tile != nil {
		t.Error("una rejilla vacía no contiene casillas")
	}
}
