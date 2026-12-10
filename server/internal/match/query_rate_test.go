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

func TestRateConsultas(t *testing.T) {
	state := model.NewState(23, model.Config{MovementDirections: model.FourMovementDirections})
	state.ActivePlayer = 1
	state.Players = []model.Player{{ID: 1}}
	state.Map = [][]model.Tile{{{Terrain: model.Terrain{Type: "terreno-ficticio", MovementCost: 1, Passable: true}}}}
	state.Units[7] = model.Unit{ID: 7, Owner: 1, Position: model.Pos{}}
	room, err := match.NewRoom(state, 1)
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
	handler, err := match.CommandWebSocketHandler(room, loop, 1, registry, match.ConnectionLimits{
		MaxMessageBytes:      1024,
		MaxMessagesPerSecond: 5,
		MaxQueriesPerSecond:  1,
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
	for index := 1; index <= 2; index++ {
		queryID := "q-" + string(rune('0'+index))
		message := `{"v":0,"tipo":"consulta","cuerpo":{"idConsulta":"` + queryID + `","consulta":"alcance_unidad","idUnidad":7}}`
		if err := connection.Write(ctx, websocket.MessageText, []byte(message)); err != nil {
			t.Fatal(err)
		}
		_, payload, err := connection.Read(ctx)
		if err != nil {
			t.Fatal(err)
		}
		envelope, err := match.DecodeEnvelope(payload)
		if err != nil {
			t.Fatal(err)
		}
		if index == 1 {
			if envelope.Type != "respuesta_consulta" {
				t.Fatalf("primera consulta = %q, se esperaba respuesta_consulta", envelope.Type)
			}
			continue
		}
		var body match.QueryErrorMessage
		if err := json.Unmarshal(envelope.Body, &body); err != nil {
			t.Fatal(err)
		}
		if envelope.Type != "error_consulta" || body.QueryID != queryID || body.Code != match.QueryRateLimitCode {
			t.Fatalf("segunda consulta = envelope %+v, cuerpo %+v", envelope, body)
		}
	}
}
