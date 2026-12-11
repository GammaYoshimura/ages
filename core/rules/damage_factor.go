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
