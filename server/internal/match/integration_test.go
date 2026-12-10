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

func TestPartidaDosClientesConReloj(t *testing.T) {
	state := model.NewState(23, model.Config{TurnLimitMS: 60_000, TurnCounterMode: model.TurnCounterPerRound})
	state.ActivePlayer = 1
	state.Players = []model.Player{{ID: 1}, {ID: 2}}
	if err := state.StartTurnAt(time.Now().Add(-time.Minute).UnixMilli()); err != nil {
		t.Fatal(err)
	}
	room, err := match.NewRoomWithID("p-reloj", state, 2)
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
	registry := match.NewRegistry()
	if err := match.RegisterCoreCommands(registry); err != nil {
		t.Fatal(err)
	}
	limits := match.ConnectionLimits{MaxMessageBytes: 1024, MaxMessagesPerSecond: 10, MaxQueriesPerSecond: 5}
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
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	dial := func(path string) *websocket.Conn {
		t.Helper()
		connection, _, err := websocket.Dial(ctx, "ws"+strings.TrimPrefix(server.URL, "http")+path, nil)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = connection.CloseNow() })
		if err := connection.Write(ctx, websocket.MessageText, []byte(`{"v":0,"tipo":"ping","cuerpo":{"marca":"ready"}}`)); err != nil {
			t.Fatal(err)
		}
		if _, _, err := connection.Read(ctx); err != nil {
			t.Fatal(err)
		}
		return connection
	}
	connectionOne := dial("/p1")
	connectionTwo := dial("/p2")
	if err := clock.Arm(); err != nil {
		t.Fatal(err)
	}
	readMessage := func(connection *websocket.Conn, expectedType string) match.Envelope {
		t.Helper()
		_, payload, err := connection.Read(ctx)
		if err != nil {
			t.Fatal(err)
		}
		envelope, err := match.DecodeEnvelope(payload)
		if err != nil || envelope.Type != expectedType {
			t.Fatalf("mensaje = %+v, error %v; se esperaba %q", envelope, err, expectedType)
		}
		return envelope
	}
	readTurnChange := func(connection *websocket.Conn, expectedPlayer model.PlayerID) {
		t.Helper()
		envelope := readMessage(connection, "eventos")
		var batch struct {
			StateSequence uint64 `json:"seqEstado"`
		}
		if err := json.Unmarshal(envelope.Body, &batch); err != nil || batch.StateSequence == 0 {
			t.Fatalf("secuencia del lote = %+v, error %v", batch, err)
		}
		turnEnvelope := readMessage(connection, "cambio_turno")
		var turn match.TurnChange
		if err := json.Unmarshal(turnEnvelope.Body, &turn); err != nil {
			t.Fatal(err)
		}
		if turn.ActivePlayer != expectedPlayer || turn.DeadlineUTC.IsZero() {
			t.Fatalf("cambio de turno = %+v, se esperaba jugador %d", turn, expectedPlayer)
		}
	}
	readTurnChange(connectionOne, 2)
	readTurnChange(connectionTwo, 2)
	if room.Game().Snapshot().ActivePlayer != 2 {
		t.Fatal("el reloj no avanzó al segundo jugador")
	}
	if err := connectionTwo.Write(ctx, websocket.MessageText, []byte(`{"v":0,"tipo":"comando","cuerpo":{"idComando":"c-1","seq":1,"comando":"FINALIZAR_DIA"}}`)); err != nil {
		t.Fatal(err)
	}
	readTurnChange(connectionOne, 1)
	readTurnChange(connectionTwo, 1)
	if room.Game().Snapshot().ActivePlayer != 1 {
		t.Fatal("FINALIZAR_DIA no devolvió el turno al primer jugador")
	}
}
