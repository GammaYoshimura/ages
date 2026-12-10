package rules_test

import (
	"crypto/sha256"
	"testing"

	"edades/core/model"
	"edades/core/rules"
)

func TestDeterminismo(t *testing.T) {
	commands := []rules.Command{
		{Type: "MOVER", PlayerID: 1, UnitID: ptr(model.UnitID(1)), Destination: ptr(model.Pos{X: 1}), Sequence: 1},
		{Type: "FINALIZAR_DIA", PlayerID: 1, Sequence: 2},
		{Type: "FINALIZAR_DIA", PlayerID: 2, Sequence: 1},
		{Type: "MOVER", PlayerID: 1, UnitID: ptr(model.UnitID(1)), Destination: ptr(model.Pos{}), Sequence: 3},
	}
	var expected [32]byte
	for repetition := range 100 {
		state := deterministicFixture()
		for _, command := range commands {
			result, _, err := rules.Apply(state, command)
			if err != nil {
				t.Fatalf("repetición %d, comando %s: %v", repetition, command.Type, err)
			}
			state = result
		}
		encoded, err := model.EncodeState(state)
		if err != nil {
			t.Fatal(err)
		}
		hash := sha256.Sum256(encoded)
		if repetition == 0 {
			expected = hash
		} else if hash != expected {
			t.Fatalf("repetición %d produjo hash %x; se esperaba %x", repetition, hash, expected)
		}
	}
}

func deterministicFixture() model.GameState {
	state := model.NewState(42, model.Config{
		MovementDirections: model.FourMovementDirections,
		TurnCounterMode:    model.TurnCounterPerRound,
	})
	state.ActivePlayer = 1
	state.Players = []model.Player{{ID: 1}, {ID: 2}}
	state.Map = [][]model.Tile{make([]model.Tile, 2)}
	for x := range state.Map[0] {
		state.Map[0][x].Terrain = model.Terrain{Type: "terreno-ficticio-a", MovementCost: 1, Passable: true}
	}
	state.Map[0][0].Occupant = model.Occupant{Kind: model.OccupantUnit, ID: 1}
	state.Units[1] = model.Unit{ID: 1, Owner: 1, Position: model.Pos{}, MovementPerTurn: 1, MovementLeft: 1}
	return state
}
