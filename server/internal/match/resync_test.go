package match_test

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"edades/core/model"
	"edades/server/internal/match"
	"github.com/coder/websocket"
)

func TestResync(t *testing.T) {
	state := model.NewState(23, model.Config{})
	state.ActivePlayer = 1
	state.Players = []model.Player{{ID: 1}, {ID: 2}}
	room, err := match.NewRoomWithID("p-prueba", state, 2)
	if err != nil {
		t.Fatal(err)
	}
	loop, err := match.NewCommandLoop(0)
	if err != nil {
		t.Fatal(err)
	}
	defer loop.Close()
	registry := match.NewRegistry()
	handler, err := match.CommandWebSocketHandler(room, loop, 1, registry, match.ConnectionLimits{
		MaxMessageBytes:      1024,
		MaxMessagesPerSecond: 5,
		MaxQueriesPerSecond:  5,
	})
	if err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(handler)
	defer server.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	connection, _, err := websocket.Dial(ctx, "ws"+strings.TrimPrefix(server.URL, "http"), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = connection.CloseNow() }()
	if err := connection.Write(ctx, websocket.MessageText, []byte(`{"v":0,"tipo":"resincronizar","cuerpo":{"partidaId":"p-prueba","seqEstado":9}}`)); err != nil {
		t.Fatal(err)
	}
	_, payload, err := connection.Read(ctx)
	if err != nil {
		t.Fatal(err)
	}
	envelope, err := match.DecodeEnvelope(payload)
	if err != nil || envelope.Type != "estado_completo" {
		t.Fatalf("respuesta de resincronización = %+v, error %v", envelope, err)
	}
	var complete match.CompleteState
	if err := json.Unmarshal(envelope.Body, &complete); err != nil {
		t.Fatal(err)
	}
	if complete.MatchID != "p-prueba" || complete.StateSequence != 0 || complete.State.ActivePlayer != 1 {
		t.Fatalf("estado reenviado = %+v", complete)
	}
}
