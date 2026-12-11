package rules

import (
	"fmt"
	"math"

	"edades/core/data"
	"edades/core/model"
	"edades/core/rng"
)

func RandomDamageFactor(state *model.GameState, value data.FloatRange) (float64, error) {
	if state == nil {
		return 0, fmt.Errorf("falta el estado de la partida")
	}
	if value.Minimum == nil || value.Maximum == nil {
		return 0, fmt.Errorf("el rango del factor aleatorio está pendiente")
	}
	minimum, maximum := *value.Minimum, *value.Maximum
	if math.IsNaN(minimum) || math.IsInf(minimum, 0) || math.IsNaN(maximum) || math.IsInf(maximum, 0) || minimum >= maximum {
		return 0, fmt.Errorf("rango del factor aleatorio no válido")
	}
	generator := rng.FromState(state.RNGState)
	unit := float64(generator.Uint32()) / 4294967296
	state.RNGState = generator.State()
	return minimum + unit*(maximum-minimum), nil
}

// CalculateDamageWithFactor applies a random multiplier to already calculated base damage.
func CalculateDamageWithFactor(baseDamage int, factor float64) (int, error) {
	if baseDamage < 0 || math.IsNaN(factor) || math.IsInf(factor, 0) || factor < 0 {
		return 0, fmt.Errorf("daño base o factor aleatorio no válido")
	}
	result := math.Floor(float64(baseDamage) * factor)
	maxInt := int(^uint(0) >> 1)
	if math.IsInf(result, 0) || result >= float64(maxInt) {
		return 0, fmt.Errorf("daño calculado fuera de rango")
	}
	return int(result), nil
}
