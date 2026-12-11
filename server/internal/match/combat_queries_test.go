package match_test

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"edades/core/data"
	"edades/core/model"
	"edades/server/internal/match"
	"github.com/coder/websocket"
)

func TestConsultasDeCombateContraServidor(t *testing.T) {
	state := model.NewState(23, model.Config{MovementDirections: model.FourMovementDirections})
	state.ActivePlayer = 1
	state.Players = []model.Player{{ID: 1}, {ID: 2}}
	state.Map = [][]model.Tile{{
		{Terrain: model.Terrain{Type: "terreno-ficticio", MovementCost: 1, Passable: true}},
		{Terrain: model.Terrain{Type: "terreno-ficticio", MovementCost: 1, Passable: true}},
		{Terrain: model.Terrain{Type: "terreno-ficticio", MovementCost: 1, Passable: true}},
	}}
	if err := model.AddUnit(&state, model.Unit{ID: 1, Type: "unidad-ficticia-a", Owner: 1, Position: model.Pos{}, Health: 10, ActionsLeft: 1}); err != nil {
		t.Fatal(err)
	}
	if err := model.AddUnit(&state, model.Unit{ID: 2, Type: "unidad-ficticia-b", Owner: 2, Position: model.Pos{X: 1}, Health: 8, ActionsLeft: 1}); err != nil {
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
	registry := match.NewRegistry()
	if err := match.RegisterCoreQueriesWithCombat(registry, fixtureCombatQueryData()); err != nil {
		t.Fatal(err)
	}
	handler, err := match.CommandWebSocketHandler(room, loop, 1, registry, match.ConnectionLimits{
		MaxMessageBytes: 1024, MaxMessagesPerSecond: 5, MaxQueriesPerSecond: 5,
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

	queries := []string{
		`{"v":0,"tipo":"consulta","cuerpo":{"idConsulta":"q-targets","consulta":"objetivos_unidad","idUnidad":1}}`,
		`{"v":0,"tipo":"consulta","cuerpo":{"idConsulta":"q-estimate","consulta":"estimar_daño","idUnidad":1,"idObjetivo":2}}`,
	}
	if err := connection.Write(ctx, websocket.MessageText, []byte(queries[0])); err != nil {
		t.Fatal(err)
	}
	_, payload, err := connection.Read(ctx)
	if err != nil {
		t.Fatal(err)
	}
	envelope, err := match.DecodeEnvelope(payload)
	if err != nil || envelope.Type != "respuesta_consulta" {
		t.Fatalf("respuesta objetivos = %+v, error %v", envelope, err)
	}
	var targets match.TargetsQueryResponse
	if err := json.Unmarshal(envelope.Body, &targets); err != nil {
		t.Fatal(err)
	}
	if targets.QueryID != "q-targets" || len(targets.Targets) != 1 || targets.Targets[0] != 2 {
		t.Fatalf("objetivos recibidos = %+v", targets)
	}

	if err := connection.Write(ctx, websocket.MessageText, []byte(queries[1])); err != nil {
		t.Fatal(err)
	}
	_, payload, err = connection.Read(ctx)
	if err != nil {
		t.Fatal(err)
	}
	envelope, err = match.DecodeEnvelope(payload)
	if err != nil || envelope.Type != "respuesta_consulta" {
		t.Fatalf("respuesta estimación = %+v, error %v", envelope, err)
	}
	var estimate match.DamageEstimateQueryResponse
	if err := json.Unmarshal(envelope.Body, &estimate); err != nil {
		t.Fatal(err)
	}
	if estimate.QueryID != "q-estimate" || estimate.DamageMinimum != 5 || estimate.DamageMaximum != 6 {
		t.Fatalf("estimación recibida = %+v", estimate)
	}
}

func TestProtocoloAtacar(t *testing.T) {
	state := model.NewState(23, model.Config{MovementDirections: model.FourMovementDirections})
	state.ActivePlayer = 1
	state.Players = []model.Player{{ID: 1}, {ID: 2}}
	state.Map = [][]model.Tile{{
		{Terrain: model.Terrain{Type: "terreno-ficticio", MovementCost: 1, Passable: true}},
		{Terrain: model.Terrain{Type: "terreno-ficticio", MovementCost: 1, Passable: true}},
	}}
	if err := model.AddUnit(&state, model.Unit{ID: 1, Type: "unidad-ficticia-a", Owner: 1, Position: model.Pos{}, Health: 10, ActionsLeft: 1}); err != nil {
		t.Fatal(err)
	}
	if err := model.AddUnit(&state, model.Unit{ID: 2, Type: "unidad-ficticia-b", Owner: 2, Position: model.Pos{X: 1}, Health: 8, ActionsLeft: 1}); err != nil {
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
	registry := match.NewRegistry()
	combat := fixtureCombatQueryData()
	if err := match.RegisterCoreCommandsWithCombat(registry, combat); err != nil {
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

	before := room.Game().Snapshot()
	command := `{"v":0,"tipo":"comando","cuerpo":{"idComando":"c-attack","seq":1,"comando":"ATACAR","idUnidad":1,"idObjetivo":2,"daño":9999}}`
	if err := connection.Write(ctx, websocket.MessageText, []byte(command)); err != nil {
		t.Fatal(err)
	}
	_, payload, err := connection.Read(ctx)
	if err != nil {
		t.Fatal(err)
	}
	envelope, err := match.DecodeEnvelope(payload)
	if err != nil || envelope.Type != "eventos" {
		t.Fatalf("respuesta de ataque = %+v, error %v, payload %s", envelope, err, payload)
	}
	var batch struct {
		Events []struct {
			Type       string `json:"evento"`
			Applied    *int   `json:"daño"`
			AttackerID *int   `json:"idAtacante"`
			TargetID   *int   `json:"idObjetivo"`
		} `json:"eventos"`
	}
	if err := json.Unmarshal(envelope.Body, &batch); err != nil {
		t.Fatal(err)
	}
	if len(batch.Events) != 1 || batch.Events[0].Type != "DAÑO" || batch.Events[0].Applied == nil || *batch.Events[0].Applied < 5 || *batch.Events[0].Applied > 6 {
		t.Fatalf("evento de ataque = %+v (el daño del cliente debe ignorarse)", batch.Events)
	}
	if batch.Events[0].AttackerID == nil || *batch.Events[0].AttackerID != 1 || batch.Events[0].TargetID == nil || *batch.Events[0].TargetID != 2 {
		t.Fatalf("identificadores del evento = %+v", batch.Events[0])
	}
	after := room.Game().Snapshot()
	if after.Units[2].Health != 8-*batch.Events[0].Applied || after.Units[1].ActionsLeft != 0 || after.RNGState == before.RNGState {
		t.Fatalf("estado tras ataque = objetivo vida %d, acciones %d, RNG %d", after.Units[2].Health, after.Units[1].ActionsLeft, after.RNGState)
	}
}

func fixtureCombatQueryData() *match.CombatQueryData {
	factorMinimum, factorMaximum := 0.9, 1.1
	rangeMinimum, rangeMaximum := 1, 2
	metric := data.DistanceManhattan
	baseDamageA, baseDamageB := 4, 3
	advantage, reverseAdvantage := 1.5, 1.0
	return &match.CombatQueryData{
		Definition: data.CombatDefinition{
			RandomFactor: data.FloatRange{Minimum: &factorMinimum, Maximum: &factorMaximum},
			AttackRange:  data.AttackRangeDefinition{Metric: &metric, Minimum: &rangeMinimum, Maximum: &rangeMaximum},
		},
		Advantages: data.NewAdvantageTable(map[string]map[string]*float64{
			"unidad-ficticia-a": {"unidad-ficticia-b": &advantage},
			"unidad-ficticia-b": {"unidad-ficticia-a": &reverseAdvantage},
		}),
		Units: map[string]data.UnitType{
			"unidad-ficticia-a": {ID: "unidad-ficticia-a", BaseDamage: &baseDamageA},
			"unidad-ficticia-b": {ID: "unidad-ficticia-b", BaseDamage: &baseDamageB},
		},
	}
}
