package match_test

import (
	"testing"
	"time"

	"edades/core/model"
	"edades/server/internal/match"
)

func TestFinPorTiempo(t *testing.T) {
	state := model.NewState(23, model.Config{TurnLimitMS: 60_000, TurnCounterMode: model.TurnCounterPerRound})
	state.ActivePlayer = 1
	state.Players = []model.Player{{ID: 1}, {ID: 2}}
	startedAt := time.Now().Add(-60 * time.Second)
	if err := state.StartTurnAt(startedAt.UnixMilli()); err != nil {
		t.Fatal(err)
	}
	room, err := match.NewRoom(state, 2)
	if err != nil {
		t.Fatal(err)
	}
	loop, err := match.NewCommandLoop(0)
	if err != nil {
		t.Fatal(err)
	}
	defer loop.Close()
	scheduler := match.NewScheduler()
	defer scheduler.Close()
	clock, err := match.NewTurnClock(room, loop, scheduler)
	if err != nil {
		t.Fatal(err)
	}
	defer clock.Stop()
	if err := clock.Arm(); err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		if room.Game().Snapshot().ActivePlayer == 2 {
			state := room.Game().Snapshot()
			if state.TurnDeadlineUTC == nil || !state.TurnDeadlineUTC.After(time.Now()) {
				t.Fatalf("no se armó el límite del siguiente turno: %+v", state.TurnDeadlineUTC)
			}
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatal("Tick no avanzó el turno al cumplirse los 60 segundos simulados")
}
