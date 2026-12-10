package world_test

import (
	"reflect"
	"testing"

	"edades/core/model"
	"edades/core/world"
)

func TestVecinos(t *testing.T) {
	grid, err := world.NewGrid(3, 3)
	if err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name       string
		position   model.Pos
		directions world.Directions
		want       []model.Pos
	}{
		{"esquina en cuatro direcciones", model.Pos{}, world.FourDirections, []model.Pos{{X: 1}, {Y: 1}}},
		{"centro en cuatro direcciones", model.Pos{X: 1, Y: 1}, world.FourDirections, []model.Pos{{X: 1}, {X: 0, Y: 1}, {X: 2, Y: 1}, {X: 1, Y: 2}}},
		{"esquina en ocho direcciones", model.Pos{}, world.EightDirections, []model.Pos{{X: 1}, {Y: 1}, {X: 1, Y: 1}}},
		{"centro en ocho direcciones", model.Pos{X: 1, Y: 1}, world.EightDirections, []model.Pos{{X: 1}, {X: 0, Y: 1}, {X: 2, Y: 1}, {X: 1, Y: 2}, {Y: 0}, {X: 2}, {Y: 2}, {X: 2, Y: 2}}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := grid.Neighbors(test.position, test.directions)
			if err != nil || !reflect.DeepEqual(got, test.want) {
				t.Fatalf("Neighbors(%v, %d) = %v, error %v, se esperaba %v", test.position, test.directions, got, err, test.want)
			}
		})
	}
	if neighbors, err := grid.Neighbors(model.Pos{X: -1}, world.FourDirections); err != nil || neighbors != nil {
		t.Fatalf("una posición fuera del mapa debería devolver nil, %v, se obtuvo %v, %v", nil, neighbors, err)
	}
	if neighbors, err := grid.Neighbors(model.Pos{}, 6); err == nil || neighbors != nil {
		t.Fatalf("se esperaba rechazar seis direcciones, se obtuvo %v, %v", neighbors, err)
	}
}
