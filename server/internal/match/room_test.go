package match_test

import (
	"testing"

	"edades/core/model"
	"edades/server/internal/match"
)

func TestSala(t *testing.T) {
	state := model.NewState(42, model.Config{})
	room, err := match.NewRoom(state, 3)
	if err != nil {
		t.Fatal(err)
	}
	seats := room.Seats()
	if len(seats) != 3 {
		t.Fatalf("asientos = %d, se esperaban 3", len(seats))
	}
	for index, seat := range seats {
		if seat.Number != index || seat.PlayerID != nil {
			t.Fatalf("asiento inicial %d = %+v", index, seat)
		}
	}
	if room.Game().Snapshot().Seed != 42 {
		t.Fatal("la sala no conserva el estado inicial")
	}
	if _, err := match.NewRoom(state, 0); err == nil {
		t.Fatal("se aceptó una sala sin asientos")
	}
}
