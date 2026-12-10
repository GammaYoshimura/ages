package world_test

import (
	"reflect"
	"testing"

	"edades/core/model"
	"edades/core/world"
)

func TestDijkstraCostes(t *testing.T) {
	grid, err := world.NewGrid(3, 2)
	if err != nil {
		t.Fatal(err)
	}
	for y := range grid {
		for x := range grid[y] {
			grid[y][x].Terrain = model.Terrain{Type: "terreno-ficticio-a", MovementCost: 1, Passable: true}
		}
	}
	grid[0][1].Terrain = model.Terrain{Type: "terreno-ficticio-b", MovementCost: 3, Passable: true}
	grid[1][1].Terrain = model.Terrain{Type: "terreno-ficticio-c"}
	want := map[model.Pos]int{
		{X: 0, Y: 0}: 0,
		{X: 1, Y: 0}: 3,
		{X: 2, Y: 0}: 4,
		{X: 0, Y: 1}: 1,
		{X: 2, Y: 1}: 5,
	}
	got, err := world.Dijkstra(grid, model.Pos{}, 5, world.FourDirections)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("costes = %v, se esperaban %v", got, want)
	}
	limited, err := world.Dijkstra(grid, model.Pos{}, 3, world.FourDirections)
	if err != nil {
		t.Fatal(err)
	}
	if _, exists := limited[model.Pos{X: 2, Y: 0}]; exists {
		t.Fatal("se incluyó una casilla fuera del presupuesto")
	}
}

func TestDijkstraInvalido(t *testing.T) {
	grid, err := world.NewGrid(1, 1)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := world.Dijkstra(grid, model.Pos{}, -1, world.FourDirections); err == nil {
		t.Fatal("un presupuesto negativo debería devolver un error")
	}
	if _, err := world.Dijkstra(grid, model.Pos{X: 1}, 1, world.FourDirections); err == nil {
		t.Fatal("un origen fuera del mapa debería devolver un error")
	}
}
