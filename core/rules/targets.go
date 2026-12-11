package rules

import (
	"fmt"
	"sort"

	"edades/core/data"
	"edades/core/model"
)

// Targets returns living enemy unit IDs within attackRange, sorted by ID.
func Targets(state *model.GameState, attackerID model.UnitID, attackRange data.AttackRangeDefinition) ([]model.UnitID, error) {
	if state == nil {
		return nil, fmt.Errorf("falta el estado de la partida")
	}
	attacker, exists := state.Units[attackerID]
	if !exists {
		return nil, fmt.Errorf("no existe la unidad atacante %d", attackerID)
	}
	if attacker.Health <= 0 {
		return nil, fmt.Errorf("la unidad atacante %d no tiene vida", attackerID)
	}
	if err := validateAttackRange(attackRange); err != nil {
		return nil, err
	}

	targets := make([]model.UnitID, 0)
	for targetID, target := range state.Units {
		if targetID == attackerID || target.Owner == attacker.Owner || target.Health <= 0 {
			continue
		}
		withinRange, err := InAttackRange(attacker.Position, target.Position, attackRange)
		if err != nil {
			return nil, err
		}
		if withinRange {
			targets = append(targets, targetID)
		}
	}
	sort.Slice(targets, func(i, j int) bool { return targets[i] < targets[j] })
	return targets, nil
}
