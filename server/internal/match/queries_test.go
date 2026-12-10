package match_test

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"edades/core/model"
	"edades/core/world"
	"edades/server/internal/match"
	"github.com/coder/websocket"
)

func TestAlcance(t *testing.T) {
	state := model.NewState(23, model.Config{MovementDirections: model.FourMovementDirections})
	state.ActivePlayer = 1
	state.Players = []model.Player{{ID: 1}, {ID: 2}}
	state.Map = [][]model.Tile{make([]model.Tile, 4)}
	for x := range state.Map[0] {
		state.Map[0][x].Terrain = model.Terrain{Type: "terreno-ficticio", MovementCost: 1, Passable: true}
	}
	state.Units[7] = model.Unit{ID: 7, Type: "unidad-ficticia", Owner: 1, MovementLeft: 2, Position: model.Pos{}}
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
	if err := match.RegisterCoreQueries(registry); err != nil {
		t.Fatal(err)
	}
	handler, err := match.CommandWebSocketHandler(room, loop, 1, registry, match.ConnectionLimits{MaxMessageBytes: 1024, MaxMessagesPerSecond: 5, MaxQueriesPerSecond: 5})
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
	if err := connection.Write(ctx, websocket.MessageText, []byte(`{"v":0,"tipo":"consulta","cuerpo":{"idConsulta":"q-1","consulta":"alcance_unidad","idUnidad":7}}`)); err != nil {
		t.Fatal(err)
	}
	_, payload, err := connection.Read(ctx)
	if err != nil {
		t.Fatal(err)
	}
	envelope, err := match.DecodeEnvelope(payload)
	if err != nil || envelope.Type != "respuesta_consulta" {
		t.Fatalf("respuesta = %+v, error %v", envelope, err)
	}
	var response match.QueryResponse
	if err := json.Unmarshal(envelope.Body, &response); err != nil {
		t.Fatal(err)
	}
	want, err := world.Reachable(state, 7, world.FourDirections, nil)
	if err != nil {
		t.Fatal(err)
	}
	got := make(map[model.Pos]int, len(response.Tiles))
	for _, tile := range response.Tiles {
		got[model.Pos{X: tile.X, Y: tile.Y}] = tile.Cost
	}
	if response.QueryID != "q-1" || len(got) != len(want) {
		t.Fatalf("respuesta de alcance = %+v; esperadas %d casillas", response, len(want))
	}
	for position, cost := range want {
		if got[position] != cost {
			t.Errorf("coste en %v = %d, esperado %d", position, got[position], cost)
		}
	}
}
