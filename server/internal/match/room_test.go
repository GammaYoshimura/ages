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

func TestUnirse(t *testing.T) {
	room, err := match.NewRoom(model.NewState(42, model.Config{}), 2)
	if err != nil {
		t.Fatal(err)
	}
	if err := room.RegisterTestToken(0, 10, "test-seat-a"); err != nil {
		t.Fatal(err)
	}
	if err := room.RegisterTestToken(1, 20, "test-seat-b"); err != nil {
		t.Fatal(err)
	}
	joined, err := room.Join("test-seat-b")
	if err != nil || joined.Number != 1 || joined.PlayerID == nil || *joined.PlayerID != 20 {
		t.Fatalf("unión del asiento B = %+v, %v", joined, err)
	}
	if _, err := room.Join("token-desconocido"); err == nil {
		t.Fatal("se aceptó un token desconocido")
	}
	if _, err := room.Join("test-seat-b"); err == nil {
		t.Fatal("se volvió a asignar un asiento ocupado")
	}
	joined, err = room.Join("test-seat-a")
	if err != nil || joined.Number != 0 || joined.PlayerID == nil || *joined.PlayerID != 10 {
		t.Fatalf("unión del asiento A = %+v, %v", joined, err)
	}
	state := room.Game().Snapshot()
	if len(state.Players) != 2 || state.Players[0].ID != 10 || state.Players[1].ID != 20 || state.ActivePlayer != 10 {
		t.Fatalf("estado tras unirse ambos jugadores = %+v", state)
	}
}
