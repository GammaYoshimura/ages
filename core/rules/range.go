package rules

import (
	"fmt"

	"edades/core/data"
	"edades/core/model"
)

// InAttackRange reports whether target is within the configured inclusive range.
// The original game's metric and values remain pending in /data.
func InAttackRange(attacker, target model.Pos, attackRange data.AttackRangeDefinition) (bool, error) {
	if err := validateAttackRange(attackRange); err != nil {
		return false, err
	}
	distance, err := attackDistance(attacker, target, *attackRange.Metric)
	if err != nil {
		return false, err
	}
	return distance >= *attackRange.Minimum && distance <= *attackRange.Maximum, nil
}

func validateAttackRange(attackRange data.AttackRangeDefinition) error {
	if attackRange.Metric == nil || attackRange.Minimum == nil || attackRange.Maximum == nil {
		return fmt.Errorf("el rango o la métrica de ataque están pendientes")
	}
	if *attackRange.Minimum < 0 || *attackRange.Maximum < *attackRange.Minimum {
		return fmt.Errorf("rango de ataque no válido: mínimo=%d máximo=%d", *attackRange.Minimum, *attackRange.Maximum)
	}
	if _, err := attackDistance(model.Pos{}, model.Pos{}, *attackRange.Metric); err != nil {
		return err
	}
	return nil
}

func attackDistance(from, to model.Pos, metric data.DistanceMetric) (int, error) {
	deltaX := absoluteDifference(from.X, to.X)
	deltaY := absoluteDifference(from.Y, to.Y)

	switch metric {
	case data.DistanceManhattan:
		return deltaX + deltaY, nil
	case data.DistanceChebyshev:
		if deltaX > deltaY {
			return deltaX, nil
		}
		return deltaY, nil
	default:
		return 0, fmt.Errorf("métrica de distancia de ataque desconocida: %q", metric)
	}
}

func absoluteDifference(first, second int) int {
	if first >= second {
		return first - second
	}
	return second - first
}
