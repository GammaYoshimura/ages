package match_test

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"edades/core/events"
	"edades/core/model"
	"edades/server/internal/match"
)

func TestCambioTurno(t *testing.T) {
	start := time.Date(2026, time.December, 10, 10, 0, 0, 0, time.UTC)
	deadline := start.Add(time.Minute)
	state := model.NewState(23, model.Config{TurnLimitMS: 60_000})
	state.ActivePlayer = 2
	state.TurnDeadlineUTC = &deadline
	room, err := match.NewRoom(state, 2)
	if err != nil {
		t.Fatal(err)
	}
	messages := make(chan []byte, 2)
	unsubscribe := room.SubscribeEvents(func(_ context.Context, payload []byte) error {
		messages <- append([]byte(nil), payload...)
		return nil
	})
	defer unsubscribe()
	activePlayer := model.PlayerID(2)
	if err := room.BroadcastEvents(context.Background(), []events.Event{{Type: events.TurnChanged, ActivePlayer: &activePlayer}}); err != nil {
		t.Fatal(err)
	}
	<-messages // eventos
	encoded := <-messages
	envelope, err := match.DecodeEnvelope(encoded)
	if err != nil {
		t.Fatal(err)
	}
	var body match.TurnChange
	if err := json.Unmarshal(envelope.Body, &body); err != nil {
		t.Fatal(err)
	}
	if envelope.Type != "cambio_turno" || !body.DeadlineUTC.Equal(deadline) || !body.StartUTC.Equal(start) || body.ActivePlayer != 2 || body.NowUTC.IsZero() {
		t.Fatalf("mensaje de cambio de turno = %+v, cuerpo %+v", envelope, body)
	}
}
