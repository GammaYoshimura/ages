package rules_test

import (
	"reflect"
	"testing"

	"edades/core/data"
	"edades/core/model"
	"edades/core/rules"
)

func TestTargetsReturnsLivingEnemiesWithinRangeInIDOrder(t *testing.T) {
	state := model.GameState{Units: map[model.UnitID]model.Unit{
		1: {ID: 1, Owner: 1, Position: model.Pos{X: 0, Y: 0}, Health: 10},
		2: {ID: 2, Owner: 1, Position: model.Pos{X: 1, Y: 0}, Health: 10}, // aliado
		5: {ID: 5, Owner: 2, Position: model.Pos{X: 0, Y: 2}, Health: 10},
		3: {ID: 3, Owner: 2, Position: model.Pos{X: 4, Y: 0}, Health: 10}, // fuera de rango
		4: {ID: 4, Owner: 2, Position: model.Pos{X: 2, Y: 0}, Health: 10},
		6: {ID: 6, Owner: 2, Position: model.Pos{X: 1, Y: 1}, Health: 0}, // muerta
	}}
	minimum, maximum := 1, 2
	metric := data.DistanceManhattan // métrica de fixture; no atribuida al original

	got, err := rules.Targets(&state, 1, data.AttackRangeDefinition{
		Metric: &metric, Minimum: &minimum, Maximum: &maximum,
	})
	if err != nil {
		t.Fatal(err)
	}
	if want := []model.UnitID{4, 5}; !reflect.DeepEqual(got, want) {
		t.Fatalf("objetivos = %v, se esperaban %v", got, want)
	}
}

func TestTargetsRejectsMissingAttackerAndPendingRange(t *testing.T) {
	state := model.GameState{Units: map[model.UnitID]model.Unit{
		1: {ID: 1, Owner: 1, Health: 10},
	}}
	if _, err := rules.Targets(&state, 2, data.AttackRangeDefinition{}); err == nil {
		t.Fatal("se aceptó una unidad atacante inexistente")
	}
	if _, err := rules.Targets(&state, 1, data.AttackRangeDefinition{}); err == nil {
		t.Fatal("se aceptó una métrica de alcance pendiente")
	}
}
