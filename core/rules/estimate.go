package rules

import (
	"fmt"
	"math"

	"edades/core/data"
)

type DamageBounds struct {
	Minimum int
	Maximum int
}

// EstimateDamage returns the inclusive output bounds for the configured half-open factor range.
// It does not accept or mutate a game state and therefore cannot consume the RNG.
func EstimateDamage(baseDamage int, factorRange data.FloatRange) (DamageBounds, error) {
	if factorRange.Minimum == nil || factorRange.Maximum == nil {
		return DamageBounds{}, fmt.Errorf("el rango del factor aleatorio está pendiente")
	}
	minimumFactor, maximumFactor := *factorRange.Minimum, *factorRange.Maximum
	if math.IsNaN(minimumFactor) || math.IsInf(minimumFactor, 0) || math.IsNaN(maximumFactor) || math.IsInf(maximumFactor, 0) || minimumFactor < 0 || minimumFactor >= maximumFactor {
		return DamageBounds{}, fmt.Errorf("rango del factor aleatorio no válido")
	}
	minimum, err := CalculateDamageWithFactor(baseDamage, minimumFactor)
	if err != nil {
		return DamageBounds{}, err
	}
	maximumUnit := float64(^uint32(0)) / 4294967296
	maximumFactorSample := minimumFactor + maximumUnit*(maximumFactor-minimumFactor)
	maximum, err := CalculateDamageWithFactor(baseDamage, maximumFactorSample)
	if err != nil {
		return DamageBounds{}, err
	}
	return DamageBounds{Minimum: minimum, Maximum: maximum}, nil
}
