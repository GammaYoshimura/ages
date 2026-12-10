package match_test

import (
	"context"
	"encoding/json"
	"testing"

	"edades/core/model"
	"edades/server/internal/match"
)

func TestRegistry(t *testing.T) {
	registry := match.NewRegistry()
	if err := registry.Register("prueba_ficticia", func(_ context.Context, room *match.Room, body json.RawMessage) (json.RawMessage, error) {
		if room == nil || room.Game().Snapshot().Seed != 23 {
			t.Fatal("el manejador no recibió la sala esperada")
		}
		return append(json.RawMessage(nil), body...), nil
	}); err != nil {
		t.Fatal(err)
	}
	room, err := match.NewRoom(model.NewState(23, model.Config{}), 1)
	if err != nil {
		t.Fatal(err)
	}
	loop, err := match.NewCommandLoop(0)
	if err != nil {
		t.Fatal(err)
	}
	defer loop.Close()

	var response json.RawMessage
	ticket, err := loop.Submit(context.Background(), func(ctx context.Context) error {
		var dispatchErr error
		response, dispatchErr = registry.Dispatch(ctx, room, match.Envelope{
			Version: match.ProtocolVersion,
			Type:    "prueba_ficticia",
			Body:    json.RawMessage(`{"marca":"registro"}`),
		})
		return dispatchErr
	})
	if err != nil {
		t.Fatal(err)
	}
	if ticket != 1 || string(response) != `{"marca":"registro"}` {
		t.Fatalf("resultado = ticket %d, cuerpo %s", ticket, response)
	}
}
