// Package rules aplica los comandos recibidos por el servidor al estado de partida.
package rules

import (
	"fmt"

	"edades/core/data"
	"edades/core/events"
	"edades/core/model"
	"edades/core/rng"
)

type Command struct {
	Type             string                     `json:"comando"`
	PlayerID         model.PlayerID             `json:"idJugador"`
	UnitID           *model.UnitID              `json:"idUnidad,omitempty"`
	TargetID         *model.UnitID              `json:"idObjetivo,omitempty"`
	Destination      *model.Pos                 `json:"destino,omitempty"`
	Sequence         uint64                     `json:"seq"`
	NowMS            *int64                     `json:"-"`
	CalculatedDamage *int                       `json:"-"`
	CombatRNGState   *rng.State                 `json:"-"`
	AttackRange      data.AttackRangeDefinition `json:"-"`
	CounterPolicy    CounterPolicy              `json:"-"`
	FlankPolicy      FlankPolicy                `json:"-"`
}

// Apply valida el tipo de comando y devuelve un estado aislado para mutaciones posteriores.
func Apply(state model.GameState, command Command) (model.GameState, []events.Event, error) {
	switch command.Type {
	case "MOVER":
		if err := validateForApply(state, command); err != nil {
			return state.Clone(), nil, err
		}
		return move(state, command)
	case "ATACAR":
		if command.CalculatedDamage == nil {
			return state.Clone(), nil, fmt.Errorf("falta el daño calculado por el servidor para ATACAR")
		}
		damage := *command.CalculatedDamage
		if command.FlankPolicy != nil && command.UnitID != nil && command.TargetID != nil {
			attacker, attackerExists := state.Units[*command.UnitID]
			target, targetExists := state.Units[*command.TargetID]
			if attackerExists && targetExists {
				adjusted, err := command.FlankPolicy.AdjustDamage(state.Clone(), attacker, target, damage)
				if err != nil {
					return state.Clone(), nil, err
				}
				if adjusted < 0 {
					return state.Clone(), nil, fmt.Errorf("daño ajustado por flanqueo negativo no válido")
				}
				damage = adjusted
			}
		}
		result, damage, err := ApplyAttack(state, command, damage, command.AttackRange)
		if err != nil {
			return result, nil, err
		}
		if command.CombatRNGState != nil {
			result.RNGState = *command.CombatRNGState
		}
		attackerID, targetID := *command.UnitID, *command.TargetID
		emitted := []events.Event{{
			Type: events.Damage, AttackerID: &attackerID, TargetID: &targetID, AppliedDamage: &damage, ActionConsumed: true,
		}}
		if _, targetStillAlive := result.Units[targetID]; !targetStillAlive {
			emitted = append(emitted, events.Event{Type: events.UnitDied, UnitID: targetID})
		}
		counterDamage, countered, counterErr := applyCounterPolicy(&result, command, command.CounterPolicy)
		if counterErr != nil {
			return state.Clone(), nil, counterErr
		}
		if countered {
			counterAttackerID, counterTargetID := targetID, attackerID
			emitted = append(emitted, events.Event{
				Type: events.Damage, AttackerID: &counterAttackerID, TargetID: &counterTargetID, AppliedDamage: &counterDamage,
			})
			if _, attackerStillAlive := result.Units[attackerID]; !attackerStillAlive {
				emitted = append(emitted, events.Event{Type: events.UnitDied, UnitID: attackerID})
			}
		}
		return result, emitted, nil
	case "FINALIZAR_DIA":
		if err := validateForApply(state, command); err != nil {
			return state.Clone(), nil, err
		}
		return finalize(state, command)
	case "RENDIRSE":
		if err := validateForApply(state, command); err != nil {
			return state.Clone(), nil, err
		}
		return surrender(state, command)
	default:
		return state.Clone(), nil, fmt.Errorf("comando desconocido: %q", command.Type)
	}
}

type VictoryCondition func(model.GameState) (model.PlayerID, bool)

// ApplyWithVictoryCondition applies a command and checks the injected victory rule on the resulting state.
func ApplyWithVictoryCondition(state model.GameState, command Command, condition VictoryCondition) (model.GameState, []events.Event, error) {
	result, emitted, err := Apply(state, command)
	if err != nil || condition == nil || result.Phase != model.PhaseTurn {
		return result, emitted, err
	}
	winner, finished := condition(result)
	if !finished {
		return result, emitted, nil
	}
	result.Phase = model.PhaseEnd
	result.TurnDeadlineUTC = nil
	result.Winner = &winner
	emitted = append(emitted, events.Event{Type: events.MatchEnded, Winner: &winner})
	return result, emitted, nil
}
