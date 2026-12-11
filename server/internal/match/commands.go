package match

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"edades/core/model"
	"edades/core/rng"
	"edades/core/rules"
)

type playerIDContextKey struct{}

func withPlayerID(ctx context.Context, playerID model.PlayerID) context.Context {
	return context.WithValue(ctx, playerIDContextKey{}, playerID)
}

func playerIDFromContext(ctx context.Context) (model.PlayerID, bool) {
	playerID, ok := ctx.Value(playerIDContextKey{}).(model.PlayerID)
	return playerID, ok
}

func RegisterCoreCommands(registry *Registry) error {
	return RegisterCoreCommandsWithCombat(registry, nil)
}

func RegisterCoreCommandsWithCombat(registry *Registry, combat *CombatQueryData) error {
	return registry.Register("comando", func(ctx context.Context, room *Room, body json.RawMessage) (json.RawMessage, error) {
		playerID, ok := playerIDFromContext(ctx)
		if !ok {
			return nil, fmt.Errorf("falta el jugador autenticado de la conexión")
		}
		var message CommandMessage
		if err := json.Unmarshal(body, &message); err != nil {
			return nil, fmt.Errorf("decodificar comando: %w", err)
		}
		switch message.Command {
		case "MOVER", "FINALIZAR_DIA", "RENDIRSE", "ATACAR":
		default:
			return nil, fmt.Errorf("comando no admitido: %q", message.Command)
		}
		nowMS := time.Now().UnixMilli()
		command := message.RuleCommand(playerID, &nowMS)
		if message.Command == "ATACAR" {
			if combat == nil {
				return nil, fmt.Errorf("faltan los datos de combate de la partida")
			}
			state := room.Game().Snapshot()
			damage, nextRNGState, err := calculateAttackDamage(state, playerID, message, combat)
			if err != nil {
				return nil, err
			}
			command.CalculatedDamage = &damage
			command.CombatRNGState = &nextRNGState
			command.AttackRange = combat.Definition.AttackRange
		}
		emitted, err := room.apply(command)
		if err != nil {
			return nil, err
		}
		encoded, err := json.Marshal(emitted)
		if err != nil {
			return nil, err
		}
		return encoded, nil
	})
}

func calculateAttackDamage(state model.GameState, playerID model.PlayerID, message CommandMessage, combat *CombatQueryData) (int, rng.State, error) {
	if message.UnitID == nil || message.TargetID == nil {
		return 0, state.RNGState, &rules.CommandError{Code: rules.ErrorInvalidTarget, Reason: "faltan la unidad atacante o el objetivo"}
	}
	attacker, exists := state.Units[*message.UnitID]
	if !exists || attacker.Owner != playerID {
		return 0, state.RNGState, &rules.CommandError{Code: rules.ErrorForeignUnit, Reason: "la unidad no pertenece al jugador"}
	}
	if attacker.ActionsLeft <= 0 {
		return 0, state.RNGState, &rules.CommandError{Code: rules.ErrorNoActions, Reason: "la unidad no tiene acciones disponibles"}
	}
	target, exists := state.Units[*message.TargetID]
	if !exists || target.Health <= 0 || target.Owner == attacker.Owner {
		return 0, state.RNGState, &rules.CommandError{Code: rules.ErrorInvalidTarget, Reason: "el objetivo no es una unidad enemiga viva"}
	}
	withinRange, err := rules.InAttackRange(attacker.Position, target.Position, combat.Definition.AttackRange)
	if err != nil {
		return 0, state.RNGState, err
	}
	if !withinRange {
		return 0, state.RNGState, &rules.CommandError{Code: rules.ErrorOutOfRange, Reason: "el objetivo está fuera del rango de ataque"}
	}
	attackerType, exists := combat.Units[attacker.Type]
	if !exists || attackerType.BaseDamage == nil {
		return 0, state.RNGState, fmt.Errorf("daño base pendiente para la unidad atacante %q", attacker.Type)
	}
	advantage, err := combat.Advantages.Multiplier(attacker.Type, target.Type)
	if err != nil {
		return 0, state.RNGState, err
	}
	if target.Position.Y < 0 || target.Position.Y >= len(state.Map) || target.Position.X < 0 || target.Position.X >= len(state.Map[target.Position.Y]) {
		return 0, state.RNGState, fmt.Errorf("posición del objetivo fuera del mapa")
	}
	damage := rules.CalculateBaseDamage(float64(*attackerType.BaseDamage), advantage, state.Map[target.Position.Y][target.Position.X].Terrain.DefenseBonus)
	stateAfterDraw := state.Clone()
	factor, err := rules.RandomDamageFactor(&stateAfterDraw, combat.Definition.RandomFactor)
	if err != nil {
		return 0, state.RNGState, err
	}
	damage, err = rules.CalculateDamageWithFactor(damage, factor)
	if err != nil {
		return 0, state.RNGState, err
	}
	return damage, stateAfterDraw.RNGState, nil
}
