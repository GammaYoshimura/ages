package match_test

import (
	"testing"

	"edades/core/model"
	"edades/server/internal/match"
)

func TestMatchNuevo(t *testing.T) {
	state := model.NewState(42, model.Config{})
	state.ActivePlayer = 3
	game := match.New(state)
	if got := game.Snapshot(); got.ActivePlayer != 3 || got.Seed != 42 {
		t.Fatalf("snapshot inicial = %+v", got)
	}
	state.ActivePlayer = 8
	if got := game.Snapshot(); got.ActivePlayer != 3 {
		t.Fatalf("Match comparte el estado del llamador: jugador activo %d", got.ActivePlayer)
	}
	snapshot := game.Snapshot()
	snapshot.ActivePlayer = 9
	if got := game.Snapshot(); got.ActivePlayer != 3 {
		t.Fatalf("Snapshot comparte el estado interno: jugador activo %d", got.ActivePlayer)
	}
}
