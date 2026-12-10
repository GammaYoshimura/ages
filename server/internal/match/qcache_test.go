package match

import (
	"testing"

	"edades/core/model"
	"edades/core/rules"
)

func TestCacheConsulta(t *testing.T) {
	state := model.NewState(23, model.Config{MovementDirections: model.FourMovementDirections})
	state.ActivePlayer = 1
	state.Players = []model.Player{{ID: 1}}
	state.Map = [][]model.Tile{make([]model.Tile, 3)}
	for x := range state.Map[0] {
		state.Map[0][x].Terrain = model.Terrain{Type: "terreno-ficticio", MovementCost: 1, Passable: true}
	}
	state.Map[0][0].Occupant = model.Occupant{Kind: model.OccupantUnit, ID: 7}
	state.Units[7] = model.Unit{ID: 7, Owner: 1, Position: model.Pos{}, MovementLeft: 2}
	room, err := NewRoom(state, 1)
	if err != nil {
		t.Fatal(err)
	}
	query := func() map[model.Pos]int {
		t.Helper()
		got, err := room.cachedReachable(7)
		if err != nil {
			t.Fatal(err)
		}
		return got
	}
	first := query()
	second := query()
	if len(first) != len(second) || room.queryCache.calculations != 1 {
		t.Fatalf("cálculos tras dos consultas = %d", room.queryCache.calculations)
	}
	if first[model.Pos{X: 2}] != 2 || second[model.Pos{X: 2}] != 2 {
		t.Fatalf("respuesta cacheada inesperada: primera=%v segunda=%v", first, second)
	}
	destination := model.Pos{X: 1}
	unitID := model.UnitID(7)
	if _, err := room.apply(rules.Command{Type: "MOVER", PlayerID: 1, UnitID: &unitID, Destination: &destination, Sequence: 1}); err != nil {
		t.Fatal(err)
	}
	afterMove := query()
	if room.queryCache.calculations != 2 || afterMove[model.Pos{X: 0}] != 1 || afterMove[model.Pos{X: 2}] != 1 {
		t.Fatalf("caché no invalidada al mover: cálculos=%d, alcance=%v", room.queryCache.calculations, afterMove)
	}
}
