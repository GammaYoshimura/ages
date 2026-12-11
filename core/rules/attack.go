package rules

import (
	"fmt"

	"edades/core/data"
	"edades/core/model"
)

// ApplyAttack applies server-calculated damage and consumes one action.
// The damage amount must be calculated by trusted server code, never supplied by a client.
func ApplyAttack(state model.GameState, command Command, damage int, attackRange data.AttackRangeDefinition) (model.GameState, int, error) {
	result, applied, err := applyAttack(state, command, damage, attackRange)
	if err != nil {
		return result, 0, err
	}
	if command.TargetID != nil {
		if target, exists := result.Units[*command.TargetID]; exists && target.Health == 0 {
			if err := removeDeadUnit(&result, *command.TargetID); err != nil {
				return state.Clone(), 0, err
			}
		}
	}
	return result, applied, nil
}

func applyAttack(state model.GameState, command Command, damage int, attackRange data.AttackRangeDefinition) (model.GameState, int, error) {
	if command.Type != "ATACAR" {
		return state.Clone(), 0, fmt.Errorf("se esperaba el comando ATACAR")
	}
	if err := validateForApply(state, command); err != nil {
		return state.Clone(), 0, err
	}
	if command.UnitID == nil || command.TargetID == nil {
		return state.Clone(), 0, &CommandError{Code: ErrorInvalidTarget, Reason: "faltan la unidad atacante o el objetivo"}
	}
	if damage < 0 {
		return state.Clone(), 0, fmt.Errorf("daño negativo no válido: %d", damage)
	}

	attacker := state.Units[*command.UnitID]
	if attacker.ActionsLeft <= 0 {
		return state.Clone(), 0, &CommandError{Code: ErrorNoActions, Reason: "la unidad no tiene acciones disponibles"}
	}
	target, exists := state.Units[*command.TargetID]
	if !exists || target.Health <= 0 || target.Owner == attacker.Owner {
		return state.Clone(), 0, &CommandError{Code: ErrorInvalidTarget, Reason: "el objetivo no es una unidad enemiga viva"}
	}
	withinRange, err := InAttackRange(attacker.Position, target.Position, attackRange)
	if err != nil {
		return state.Clone(), 0, err
	}
	if !withinRange {
		return state.Clone(), 0, &CommandError{Code: ErrorOutOfRange, Reason: "el objetivo está fuera del rango de ataque"}
	}

	result := state.Clone()
	updatedAttacker := result.Units[attacker.ID]
	updatedTarget := result.Units[target.ID]
	if damage > updatedTarget.Health {
		damage = updatedTarget.Health
	}
	updatedTarget.Health -= damage
	updatedAttacker.ActionsLeft--
	result.Units[updatedAttacker.ID] = updatedAttacker
	result.Units[updatedTarget.ID] = updatedTarget
	for index := range result.Players {
		if result.Players[index].ID == command.PlayerID {
			sequence := command.Sequence
			result.Players[index].LastSequence = &sequence
			break
		}
	}
	return result, damage, nil
}
