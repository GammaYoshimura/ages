package match_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"edades/core/model"
	"edades/server/internal/match"
	"github.com/coder/websocket"
)

func TestRendirseWS(t *testing.T) {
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
	if err := match.RegisterCoreCommands(registry); err != nil {
		t.Fatal(err)
	}
	limits := match.ConnectionLimits{MaxMessageBytes: 1024, MaxMessagesPerSecond: 5, MaxQueriesPerSecond: 5}
	playerOneHandler, err := match.CommandWebSocketHandler(room, loop, 1, registry, limits)
	if err != nil {
		t.Fatal(err)
	}
	playerTwoHandler, err := match.CommandWebSocketHandler(room, loop, 2, registry, limits)
	if err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	mux.Handle("/p1", playerOneHandler)
	mux.Handle("/p2", playerTwoHandler)
	server := httptest.NewServer(mux)
	defer server.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	connectionOne, _, err := websocket.Dial(ctx, "ws"+strings.TrimPrefix(server.URL, "http")+"/p1", nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = connectionOne.CloseNow() }()
	connectionTwo, _, err := websocket.Dial(ctx, "ws"+strings.TrimPrefix(server.URL, "http")+"/p2", nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = connectionTwo.CloseNow() }()
	if err := connectionTwo.Write(ctx, websocket.MessageText, []byte(`{"v":0,"tipo":"ping","cuerpo":{"marca":"ready"}}`)); err != nil {
		t.Fatal(err)
	}
	if _, _, err := connectionTwo.Read(ctx); err != nil {
		t.Fatal(err)
	}
	if err := connectionOne.Write(ctx, websocket.MessageText, []byte(`{"v":0,"tipo":"comando","cuerpo":{"idComando":"c-1","seq":1,"comando":"RENDIRSE"}}`)); err != nil {
		t.Fatal(err)
	}
	for _, connection := range []*websocket.Conn{connectionOne, connectionTwo} {
		_, eventPayload, err := connection.Read(ctx)
		if err != nil {
			t.Fatal(err)
		}
		_, endPayload, err := connection.Read(ctx)
		if err != nil {
			t.Fatal(err)
		}
		if envelope, err := match.DecodeEnvelope(eventPayload); err != nil || envelope.Type != "eventos" {
			t.Fatalf("primer mensaje = %+v, error %v", envelope, err)
		}
		envelope, err := match.DecodeEnvelope(endPayload)
		if err != nil || envelope.Type != "fin_partida" {
			t.Fatalf("fin de partida = %+v, error %v", envelope, err)
		}
		var body match.MatchEndedMessage
		if err := json.Unmarshal(envelope.Body, &body); err != nil {
			t.Fatal(err)
		}
		if body.Winner != 2 || body.Reason != "rendirse" {
			t.Fatalf("cuerpo de fin de partida = %+v", body)
		}
	}
	result := room.Game().Snapshot()
	if result.Phase != model.PhaseEnd || result.Winner == nil || *result.Winner != 2 {
		t.Fatalf("estado tras rendición = fase %q, ganador %v", result.Phase, result.Winner)
	}
}
