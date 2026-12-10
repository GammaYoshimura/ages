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
	mux := http.NewServeMux()
	limits := match.ConnectionLimits{MaxMessageBytes: 1024, MaxMessagesPerSecond: 5, MaxQueriesPerSecond: 5}
	playerOneHandler, err := match.CommandWebSocketHandler(room, loop, 1, registry, limits)
	if err != nil {
		t.Fatal(err)
	}
	playerTwoHandler, err := match.CommandWebSocketHandler(room, loop, 2, registry, limits)
	if err != nil {
		t.Fatal(err)
	}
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
	if err := connectionOne.Write(ctx, websocket.MessageText, []byte(`{"v":0,"tipo":"comando","cuerpo":{"idComando":"c-1","seq":1,"comando":"MOVER","idUnidad":1,"destino":{"x":2,"y":0}}}`)); err != nil {
		t.Fatal(err)
	}
	_, firstPayload, err := connectionOne.Read(ctx)
	if err != nil {
		t.Fatal(err)
	}
	_, secondPayload, err := connectionTwo.Read(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if string(firstPayload) != string(secondPayload) {
		t.Fatalf("los clientes recibieron eventos distintos: %s y %s", firstPayload, secondPayload)
	}
	eventMessage, err := match.DecodeEnvelope(firstPayload)
	if err != nil || eventMessage.Type != "eventos" {
		t.Fatalf("mensaje de difusión = %+v, error %v", eventMessage, err)
	}
	var batch struct {
		Sequence uint64 `json:"seqEstado"`
		Events   []struct {
			Type string `json:"evento"`
		} `json:"eventos"`
	}
	if err := json.Unmarshal(eventMessage.Body, &batch); err != nil {
		t.Fatal(err)
	}
	if batch.Sequence != 1 || len(batch.Events) != 1 || batch.Events[0].Type != "UNIDAD_MOVIDA" {
		t.Fatalf("lote difundido = %+v", batch)
	}
	got := room.Game().Snapshot()
	if got.Units[1].Position != (model.Pos{X: 2}) || got.Units[1].MovementLeft != 0 {
		t.Fatalf("estado tras comando WebSocket = posición %v, movimiento %d", got.Units[1].Position, got.Units[1].MovementLeft)
	}
	if got.Players[0].LastSequence == nil || *got.Players[0].LastSequence != 1 {
		t.Fatalf("secuencia no persistida: %+v", got.Players[0].LastSequence)
	}
}
