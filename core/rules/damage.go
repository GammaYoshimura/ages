package rules

import "math"

// CalculateBaseDamage applies advantage and terrain defense, rounding down to whole damage.
func CalculateBaseDamage(baseDamage, advantage, defenseBonus float64) int {
	return int(math.Floor(baseDamage * advantage * (1 - defenseBonus)))
}
