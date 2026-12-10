package world_test

import (
	"testing"

	"edades/core/model"
	"edades/core/world"
)

func TestPassPolicy(t *testing.T) {
	grid, err := world.NewGrid(3, 1)
	if err != nil {
		t.Fatal(err)
	}
	for x := range grid[0] {
		grid[0][x].Terrain = model.Terrain{Type: "terreno-ficticio-a", MovementCost: 1, Passable: true}
	}
	grid[0][1].Occupant = model.Occupant{Kind: model.OccupantUnit, ID: 2}
	if reachable := canReachEnd(t, grid, world.DefaultPassPolicy); reachable {
		t.Fatal("la política provisional debería bloquear la unidad")
	}
	if reachable := canReachEnd(t, grid, world.AllowAll{}); !reachable {
		t.Fatal("la política alternativa debería permitir pasar por la unidad")
	}
}

func canReachEnd(t *testing.T, grid world.Grid, policy world.PassPolicy) bool {
	t.Helper()
	distances, err := world.DijkstraWithPolicy(grid, model.Pos{}, 2, world.FourDirections, policy)
	if err != nil {
		t.Fatal(err)
	}
	_, reachable := distances[model.Pos{X: 2}]
	return reachable
}
