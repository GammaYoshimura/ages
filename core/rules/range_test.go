package rules_test

import (
	"testing"

	"edades/core/data"
	"edades/core/model"
	"edades/core/rules"
)

func TestInAttackRangeUsesConfiguredMetric(t *testing.T) {
	minimum, maximum := 1, 3
	metric := data.DistanceManhattan // métrica de fixture; no atribuida al original
	attackRange := data.AttackRangeDefinition{Metric: &metric, Minimum: &minimum, Maximum: &maximum}

	inside, err := rules.InAttackRange(model.Pos{X: 0, Y: 0}, model.Pos{X: 1, Y: 1}, attackRange)
	if err != nil {
		t.Fatal(err)
	}
	if !inside {
		t.Fatal("objetivo dentro del rango sintético rechazado")
	}

	outside, err := rules.InAttackRange(model.Pos{X: 0, Y: 0}, model.Pos{X: 3, Y: 1}, attackRange)
	if err != nil {
		t.Fatal(err)
	}
	if outside {
		t.Fatal("objetivo fuera del rango sintético aceptado")
	}
}

func TestInAttackRangeSupportsConfiguredChebyshevMetric(t *testing.T) {
	minimum, maximum := 1, 2
	metric := data.DistanceChebyshev
	attackRange := data.AttackRangeDefinition{Metric: &metric, Minimum: &minimum, Maximum: &maximum}

	inside, err := rules.InAttackRange(model.Pos{X: 0, Y: 0}, model.Pos{X: 2, Y: 2}, attackRange)
	if err != nil {
		t.Fatal(err)
	}
	if !inside {
		t.Fatal("distancia Chebyshev sintética debería permitir el objetivo")
	}
}

func TestInAttackRangeRejectsPendingOrInvalidConfiguration(t *testing.T) {
	if _, err := rules.InAttackRange(model.Pos{}, model.Pos{}, data.AttackRangeDefinition{}); err == nil {
		t.Fatal("se aceptó una configuración de ataque pendiente")
	}

	minimum, maximum := 0, 1
	unknownMetric := data.DistanceMetric("otra")
	if _, err := rules.InAttackRange(model.Pos{}, model.Pos{}, data.AttackRangeDefinition{
		Metric: &unknownMetric, Minimum: &minimum, Maximum: &maximum,
	}); err == nil {
		t.Fatal("se aceptó una métrica desconocida")
	}

	metric := data.DistanceManhattan
	minimum, maximum = 2, 1
	if _, err := rules.InAttackRange(model.Pos{}, model.Pos{}, data.AttackRangeDefinition{
		Metric: &metric, Minimum: &minimum, Maximum: &maximum,
	}); err == nil {
		t.Fatal("se aceptó un rango con mínimo mayor que máximo")
	}
}
