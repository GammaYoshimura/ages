package rules_test

import (
	"crypto/sha256"
	"errors"
	"reflect"
	"testing"

	"edades/core/model"
	"edades/core/rules"
)

func TestMover(t *testing.T) {
	state := movementFixture(model.FourMovementDirections)
	destination := model.Pos{X: 2}
	command := rules.Command{Type: "MOVER", PlayerID: 1, UnitID: ptr(model.UnitID(1)), Destination: &destination, Sequence: 1}

	result, events, err := rules.Apply(state, command)
	if err != nil {
		t.Fatal(err)
	}
	if len(events) != 1 || events[0].Type != "UNIDAD_MOVIDA" || events[0].UnitID != 1 || events[0].From == nil || *events[0].From != (model.Pos{}) || events[0].To == nil || *events[0].To != destination || !reflect.DeepEqual(events[0].Path, []model.Pos{{}, {X: 1}, {X: 2}}) {
		t.Fatalf("evento de movimiento inesperado: %+v", events)
	}
	unit := result.Units[1]
	if unit.Position != destination || unit.MovementLeft != 2 {
		t.Fatalf("unidad tras mover = %+v, se esperaba posición %v y 2 puntos", unit, destination)
	}
	if result.Map[0][0].Occupant.Kind != model.OccupantNone || result.Map[0][2].Occupant != (model.Occupant{Kind: model.OccupantUnit, ID: 1}) {
		t.Fatalf("ocupación del mapa no sincronizada: origen=%+v destino=%+v", result.Map[0][0].Occupant, result.Map[0][2].Occupant)
	}
	if result.Players[0].LastSequence == nil || *result.Players[0].LastSequence != 1 {
		t.Fatalf("secuencia no guardada tras movimiento aceptado: %+v", result.Players[0].LastSequence)
	}
	if state.Units[1].Position != (model.Pos{}) || state.Units[1].MovementLeft != 5 || state.Map[0][0].Occupant.Kind != model.OccupantUnit {
		t.Fatal("Apply mutó el estado de entrada")
	}
}

func TestMoverEmiteEvento(t *testing.T) {
	state := movementFixture(model.FourMovementDirections)
	destination := model.Pos{X: 2}
	command := rules.Command{Type: "MOVER", PlayerID: 1, UnitID: ptr(model.UnitID(1)), Destination: &destination, Sequence: 1}
	_, events, err := rules.Apply(state, command)
	if err != nil {
		t.Fatal(err)
	}
	wantPath := []model.Pos{{}, {X: 1}, {X: 2}}
	if len(events) != 1 {
		t.Fatalf("eventos = %+v, se esperaba uno", events)
	}
	event := events[0]
	if event.Type != "UNIDAD_MOVIDA" || event.UnitID != 1 || event.From == nil || *event.From != (model.Pos{}) || event.To == nil || *event.To != destination || !reflect.DeepEqual(event.Path, wantPath) {
		t.Fatalf("evento = %+v, se esperaba origen, destino y camino %v", event, wantPath)
	}
}

func TestMoverRespetaDireccionesConfiguradas(t *testing.T) {
	state := movementFixture(model.FourMovementDirections)
	state.Map = [][]model.Tile{make([]model.Tile, 2), make([]model.Tile, 2)}
	for y := range state.Map {
		for x := range state.Map[y] {
			state.Map[y][x].Terrain = model.Terrain{Type: "terreno-ficticio-a", MovementCost: 1, Passable: true}
		}
	}
	state.Map[0][0].Occupant = model.Occupant{Kind: model.OccupantUnit, ID: 1}
	unit := state.Units[1]
	unit.Position = model.Pos{}
	unit.MovementLeft = 1
	state.Units[1] = unit
	destination := model.Pos{X: 1, Y: 1}
	command := rules.Command{Type: "MOVER", PlayerID: 1, UnitID: ptr(model.UnitID(1)), Destination: &destination, Sequence: 1}

	if _, _, err := rules.Apply(state, command); err == nil {
		t.Fatal("4 direcciones permitieron un movimiento diagonal")
	}
	state.Config.MovementDirections = model.EightMovementDirections
	result, _, err := rules.Apply(state, command)
	if err != nil {
		t.Fatalf("8 direcciones deberían permitir el movimiento diagonal: %v", err)
	}
	if result.Units[1].Position != destination || result.Units[1].MovementLeft != 0 {
		t.Fatalf("estado tras diagonal = %+v", result.Units[1])
	}
}

func TestMoverConfigInvalida(t *testing.T) {
	state := movementFixture(0)
	destination := model.Pos{X: 1}
	command := rules.Command{Type: "MOVER", PlayerID: 1, UnitID: ptr(model.UnitID(1)), Destination: &destination, Sequence: 1}
	if _, _, err := rules.Apply(state, command); err == nil {
		t.Fatal("se aceptó una partida sin configuración de direcciones")
	}
}

func TestMoverInvalidoNoCambiaEntrada(t *testing.T) {
	state := movementFixture(model.FourMovementDirections)
	destination := model.Pos{X: 2}
	state.Units[1] = model.Unit{ID: 1, Owner: 1, Position: model.Pos{}, MovementLeft: 1}
	command := rules.Command{Type: "MOVER", PlayerID: 1, UnitID: ptr(model.UnitID(1)), Destination: &destination, Sequence: 1}
	before := state.Clone()
	beforeBytes, err := model.EncodeState(before)
	if err != nil {
		t.Fatal(err)
	}
	beforeHash := sha256.Sum256(beforeBytes)
	result, events, err := rules.Apply(state, command)
	var commandErr *rules.CommandError
	if !errors.As(err, &commandErr) || commandErr.Code != rules.ErrorUnreachable {
		t.Fatalf("Apply() error = %v, se esperaba NO_ALCANZABLE", err)
	}
	if len(events) != 0 {
		t.Fatalf("el movimiento rechazado generó eventos: %+v", events)
	}
	resultBytes, err := model.EncodeState(result)
	if err != nil {
		t.Fatal(err)
	}
	if resultHash := sha256.Sum256(resultBytes); resultHash != beforeHash {
		t.Fatalf("el hash del estado cambió tras el rechazo: antes %x, después %x", beforeHash, resultHash)
	}
	if !reflect.DeepEqual(state, before) {
		t.Fatal("el movimiento rechazado mutó el estado de entrada")
	}
}

func movementFixture(directions model.MovementDirections) model.GameState {
	state := model.NewState(42, model.Config{MovementDirections: directions})
	state.ActivePlayer = 1
	state.Players = []model.Player{{ID: 1}}
	state.Map = [][]model.Tile{make([]model.Tile, 3)}
	for x := range state.Map[0] {
		state.Map[0][x].Terrain = model.Terrain{Type: "terreno-ficticio-a", MovementCost: 1, Passable: true}
	}
	state.Map[0][1].Terrain.MovementCost = 2
	state.Map[0][0].Occupant = model.Occupant{Kind: model.OccupantUnit, ID: 1}
	state.Units[1] = model.Unit{ID: 1, Owner: 1, Position: model.Pos{}, MovementLeft: 5}
	return state
}
