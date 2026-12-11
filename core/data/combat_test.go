package data_test

import (
	"testing"

	"edades/core/data"
)

func TestLoadCombatFactorRangeFixture(t *testing.T) {
	definitions, err := data.Load(fixtureFS(t))
	if err != nil {
		t.Fatal(err)
	}
	rangeValue := definitions.Combat.RandomFactor
	if rangeValue.Minimum == nil || *rangeValue.Minimum != 0.9 || rangeValue.Maximum == nil || *rangeValue.Maximum != 1.1 {
		t.Fatalf("rango sintético de factor inesperado: %+v", rangeValue)
	}
}

func TestLoadCombatAttackRangeFixture(t *testing.T) {
	definitions, err := data.Load(fixtureFS(t))
	if err != nil {
		t.Fatal(err)
	}
	attackRange := definitions.Combat.AttackRange
	if attackRange.Metric == nil || *attackRange.Metric != data.DistanceManhattan ||
		attackRange.Minimum == nil || *attackRange.Minimum != 1 ||
		attackRange.Maximum == nil || *attackRange.Maximum != 3 {
		t.Fatalf("rango sintético de ataque inesperado: %+v", attackRange)
	}
}
