package rules_test

import (
	"encoding/json"
	"testing"

	"edades/core/data"
	"edades/core/model"
	"edades/core/rules"
)

func TestApplyAttackDamagesEnemyAndConsumesAction(t *testing.T) {
	state := attackTestState()
	attackerID, targetID := model.UnitID(1), model.UnitID(2)
	minimum, maximum := 1, 2
	metric := data.DistanceManhattan // métrica de fixture; no atribuida al original

	result, applied, err := rules.ApplyAttack(state, rules.Command{
		Type: "ATACAR", PlayerID: 1, UnitID: &attackerID, TargetID: &targetID, Sequence: 7,
	}, 4, data.AttackRangeDefinition{Metric: &metric, Minimum: &minimum, Maximum: &maximum})
	if err != nil {
		t.Fatal(err)
	}
	if applied != 4 || result.Units[targetID].Health != 6 {
		t.Fatalf("daño aplicado=%d, vida objetivo=%d; se esperaba 4 y 6", applied, result.Units[targetID].Health)
	}
	if got := result.Units[attackerID].ActionsLeft; got != 0 {
		t.Fatalf("acciones restantes=%d, se esperaba 0", got)
	}
	if got := state.Units[targetID].Health; got != 10 {
		t.Fatalf("el estado de entrada se mutó: vida=%d", got)
	}
	if got := result.Players[0].LastSequence; got == nil || *got != 7 {
		t.Fatalf("secuencia guardada inesperada: %v", got)
	}
}

func TestApplyDispatchesAttackUsingServerCalculatedDamage(t *testing.T) {
	state := attackTestState()
	attackerID, targetID := model.UnitID(1), model.UnitID(2)
	damage := 3
	minimum, maximum := 1, 2
	metric := data.DistanceManhattan
	command := rules.Command{
		Type: "ATACAR", PlayerID: 1, UnitID: &attackerID, TargetID: &targetID, Sequence: 9,
		CalculatedDamage: &damage,
		AttackRange:      data.AttackRangeDefinition{Metric: &metric, Minimum: &minimum, Maximum: &maximum},
	}

	result, emitted, err := rules.Apply(state, command)
	if err != nil {
		t.Fatal(err)
	}
	if result.Units[targetID].Health != 7 || result.Units[attackerID].ActionsLeft != 0 {
		t.Fatalf("resultado ATACAR inesperado: vida=%d acciones=%d", result.Units[targetID].Health, result.Units[attackerID].ActionsLeft)
	}
	if len(emitted) != 1 || emitted[0].Type != "DAÑO" || emitted[0].AttackerID == nil || *emitted[0].AttackerID != attackerID || emitted[0].TargetID == nil || *emitted[0].TargetID != targetID || emitted[0].AppliedDamage == nil || *emitted[0].AppliedDamage != 3 {
		t.Fatalf("evento de daño inesperado: %+v", emitted)
	}
	encoded, err := json.Marshal(emitted[0])
	if err != nil {
		t.Fatal(err)
	}
	if string(encoded) != `{"evento":"DAÑO","idAtacante":1,"idObjetivo":2,"daño":3}` {
		t.Fatalf("JSON de DAÑO inesperado: %s", encoded)
	}
}

func TestApplyAttackRejectsInvalidTargetWithoutMutation(t *testing.T) {
	state := attackTestState()
	attackerID, targetID := model.UnitID(1), model.UnitID(3)
	minimum, maximum := 1, 2
	metric := data.DistanceManhattan

	result, _, err := rules.ApplyAttack(state, rules.Command{
		Type: "ATACAR", PlayerID: 1, UnitID: &attackerID, TargetID: &targetID, Sequence: 8,
	}, 2, data.AttackRangeDefinition{Metric: &metric, Minimum: &minimum, Maximum: &maximum})
	if err == nil {
		t.Fatal("se aceptó un objetivo aliado")
	}
	if result.Units[attackerID].ActionsLeft != state.Units[attackerID].ActionsLeft || result.Units[targetID].Health != state.Units[targetID].Health {
		t.Fatal("un ataque rechazado mutó el estado")
	}
}

func TestApplyAttackRejectsOutOfRangeAndUnavailableAction(t *testing.T) {
	state := attackTestState()
	attackerID, targetID := model.UnitID(1), model.UnitID(2)
	minimum, maximum := 1, 1
	metric := data.DistanceManhattan
	attackRange := data.AttackRangeDefinition{Metric: &metric, Minimum: &minimum, Maximum: &maximum}

	if _, _, err := rules.ApplyAttack(state, rules.Command{
		Type: "ATACAR", PlayerID: 1, UnitID: &attackerID, TargetID: &targetID,
	}, 2, attackRange); err == nil {
		t.Fatal("se aceptó un objetivo fuera de rango")
	}

	minimum, maximum = 1, 2
	state.Units[attackerID] = model.Unit{ID: attackerID, Owner: 1, Position: model.Pos{}, Health: 10, ActionsLeft: 0}
	if _, _, err := rules.ApplyAttack(state, rules.Command{
		Type: "ATACAR", PlayerID: 1, UnitID: &attackerID, TargetID: &targetID,
	}, 2, attackRange); err == nil {
		t.Fatal("se aceptó un ataque sin acciones disponibles")
	}
}

func attackTestState() model.GameState {
	return model.GameState{
		ActivePlayer: 1,
		Phase:        model.PhaseTurn,
		Players:      []model.Player{{ID: 1}, {ID: 2}},
		Units: map[model.UnitID]model.Unit{
			1: {ID: 1, Type: "unidad-ficticia-a", Owner: 1, Position: model.Pos{X: 0}, Health: 10, ActionsLeft: 1},
			2: {ID: 2, Type: "unidad-ficticia-b", Owner: 2, Position: model.Pos{X: 2}, Health: 10, ActionsLeft: 1},
			3: {ID: 3, Type: "unidad-aliada", Owner: 1, Position: model.Pos{X: 1}, Health: 10, ActionsLeft: 1},
		},
	}
}
