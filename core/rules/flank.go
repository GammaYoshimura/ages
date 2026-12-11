package rules

import "edades/core/model"

// FlankPolicy injects game-specific flank conditions and damage changes. A nil policy disables flanking.
type FlankPolicy interface {
	AdjustDamage(state model.GameState, attacker, defender model.Unit, damage int) (int, error)
}
