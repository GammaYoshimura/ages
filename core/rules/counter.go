package rules

import (
	"fmt"

	"edades/core/model"
)

// CounterPolicy injects game-specific counterattack rules. A nil policy disables counterattacks.
type CounterPolicy interface {
	CounterDamage(state *model.GameState, defender, attacker model.Unit) (damage int, responds bool, err error)
}

func applyCounterPolicy(state *model.GameState, command Command, policy CounterPolicy) (int, bool, error) {
	if policy == nil {
		return 0, false, nil
	}
	if command.UnitID == nil || command.TargetID == nil {
		return 0, false, nil
	}
	defender, defenderAlive := state.Units[*command.TargetID]
	attacker, attackerAlive := state.Units[*command.UnitID]
	if !defenderAlive || !attackerAlive {
		return 0, false, nil
	}
	damage, responds, err := policy.CounterDamage(state, defender, attacker)
	if err != nil {
		return 0, false, err
	}
	if !responds {
		return 0, false, nil
	}
	if damage < 0 {
		return 0, false, fmt.Errorf("daño de contraataque negativo no válido")
	}
	if damage > attacker.Health {
		damage = attacker.Health
	}
	attacker.Health -= damage
	state.Units[attacker.ID] = attacker
	if attacker.Health == 0 {
		if err := removeDeadUnit(state, attacker.ID); err != nil {
			return 0, false, err
		}
	}
	return damage, true, nil
}
