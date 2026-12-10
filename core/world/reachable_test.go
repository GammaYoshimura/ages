package world_test

import (
	"testing"

	"edades/core/model"
	"edades/core/world"
)

func TestReachable(t *testing.T) {
	state := model.NewState(42, model.Config{})
	state.Map = [][]model.Tile{make([]model.Tile, 4)}
	for x := range state.Map[0] {
		state.Map[0][x].Terrain = model.Terrain{Type: "terreno-ficticio-a", MovementCost: 1, Passable: true}
	}
	state.Units[1] = model.Unit{ID: 1, Position: model.Pos{}, MovementLeft: 2}
	state.Map[0][1].Terrain = model.Terrain{Type: "terreno-ficticio-b", MovementCost: 3, Passable: true}
	state.Map[0][3].Terrain = model.Terrain{Type: "terreno-ficticio-c"}
	state.Map[0][0].Occupant = model.Occupant{Kind: model.OccupantUnit, ID: 1}
	state.Map[0][2].Occupant = model.Occupant{Kind: model.OccupantBuilding, ID: 1}
	reachable, err := world.Reachable(state, 1, world.FourDirections, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(reachable) != 1 || reachable[model.Pos{}] != 0 {
		t.Fatalf("casillas alcanzables = %v, solo se esperaba la casilla de origen", reachable)
	}
	state.Map[0][1].Terrain.MovementCost = 2
	reachable, err = world.Reachable(state, 1, world.FourDirections, nil)
	if err != nil {
		t.Fatal(err)
	}
	if reachable[model.Pos{X: 1}] != 2 {
		t.Fatalf("coste restante de la casilla (1,0) = %d", reachable[model.Pos{X: 1}])
	}
	if _, exists := reachable[model.Pos{X: 2}]; exists {
		t.Fatal("casilla ocupada por un edificio incluida en el alcance")
	}
	if _, exists := reachable[model.Pos{X: 3}]; exists {
		t.Fatal("casilla intransitable incluida en el alcance")
	}
	if _, exists := reachable[model.Pos{X: 1, Y: 1}]; exists {
		t.Fatal("casilla fuera del grid incluida en el alcance")
	}
	state.Units[1] = model.Unit{ID: 1, Position: model.Pos{}, MovementLeft: 4}
	state.Map[0][2].Occupant = model.Occupant{Kind: model.OccupantUnit, ID: 2}
	reachable, err = world.Reachable(state, 1, world.FourDirections, world.AllowAll{})
	if err != nil || reachable[model.Pos{X: 2}] != 3 {
		t.Fatalf("la política de paso no cambió el alcance: %v, error %v", reachable, err)
	}
	if _, err := world.Reachable(state, 99, world.FourDirections, nil); err == nil {
		t.Fatal("una unidad inexistente debería devolver un error")
	}
}
