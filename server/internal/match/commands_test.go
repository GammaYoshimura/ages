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

func TestProtocoloMover(t *testing.T) {
	state := model.NewState(23, model.Config{MovementDirections: model.FourMovementDirections})
	state.ActivePlayer = 1
	state.Players = []model.Player{{ID: 1}, {ID: 2}}
	state.Map = [][]model.Tile{make([]model.Tile, 3)}
	for x := range state.Map[0] {
		state.Map[0][x].Terrain = model.Terrain{Type: "terreno-ficticio", MovementCost: 1, Passable: true}
	}
	state.Map[0][0].Occupant = model.Occupant{Kind: model.OccupantUnit, ID: 1}
	state.Units[1] = model.Unit{ID: 1, Type: "unidad-ficticia", Owner: 1, MovementPerTurn: 2, MovementLeft: 2, Position: model.Pos{}, Health: 1, MaxHealth: 1}
	room, err := match.NewRoom(state, 2)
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
	handler, err := match.CommandWebSocketHandler(room, loop, 1, registry, match.ConnectionLimits{MaxMessageBytes: 1024, MaxMessagesPerSecond: 5})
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
	if err := connection.Write(ctx, websocket.MessageText, []byte(`{"v":0,"tipo":"comando","cuerpo":{"idComando":"c-1","seq":1,"comando":"MOVER","idUnidad":1,"destino":{"x":2,"y":0}}}`)); err != nil {
		t.Fatal(err)
	}
	if err := connection.Write(ctx, websocket.MessageText, []byte(`{"v":0,"tipo":"ping","cuerpo":{"marca":"sync"}}`)); err != nil {
		t.Fatal(err)
	}
	_, payload, err := connection.Read(ctx)
	if err != nil {
		t.Fatal(err)
	}
	response, err := match.DecodeEnvelope(payload)
	if err != nil || response.Type != "pong" {
		t.Fatalf("respuesta de sincronización = %+v, error %v", response, err)
	}
	got := room.Game().Snapshot()
	if got.Units[1].Position != (model.Pos{X: 2}) || got.Units[1].MovementLeft != 0 {
		t.Fatalf("estado tras comando WebSocket = posición %v, movimiento %d", got.Units[1].Position, got.Units[1].MovementLeft)
	}
	if got.Players[0].LastSequence == nil || *got.Players[0].LastSequence != 1 {
		t.Fatalf("secuencia no persistida: %+v", got.Players[0].LastSequence)
	}
	if _, err := json.Marshal(got); err != nil {
		t.Fatal(err)
	}
}
