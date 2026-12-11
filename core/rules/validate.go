package rules

import (
	"fmt"

	"edades/core/model"
)

type ErrorCode string

const (
	ErrorOutOfTurn     ErrorCode = "FUERA_DE_TURNO"
	ErrorDuplicate     ErrorCode = "COMANDO_DUPLICADO"
	ErrorForeignUnit   ErrorCode = "UNIDAD_AJENA"
	ErrorTimeExpired   ErrorCode = "TIEMPO_AGOTADO"
	ErrorUnreachable   ErrorCode = "NO_ALCANZABLE"
	ErrorInvalidTarget ErrorCode = "OBJETIVO_INVALIDO"
	ErrorNoActions     ErrorCode = "SIN_ACCIONES"
	ErrorOutOfRange    ErrorCode = "FUERA_DE_RANGO"
)

// CommandError provides a stable protocol code and a readable reason.
type CommandError struct {
	Code   ErrorCode
	Reason string
}

func (err *CommandError) Error() string {
	return fmt.Sprintf("%s: %s", err.Code, err.Reason)
}

// Validate checks common command permissions without changing the state.
func Validate(state model.GameState, command Command) error {
	return ValidateAt(state, command, 0)
}

// ValidateAt applies common checks at an explicit Unix timestamp in milliseconds.
func ValidateAt(state model.GameState, command Command, nowMS int64) error {
	if state.Phase != model.PhaseTurn {
		return &CommandError{Code: ErrorTimeExpired, Reason: "la partida no está en un turno activo"}
	}
	if state.TurnDeadlineUTC != nil && nowMS >= state.TurnDeadlineUTC.UnixMilli() {
		return &CommandError{Code: ErrorTimeExpired, Reason: "el límite de tiempo del turno ha vencido"}
	}
	if command.PlayerID != state.ActivePlayer {
		return &CommandError{Code: ErrorOutOfTurn, Reason: "el jugador no tiene el turno activo"}
	}

	playerIndex := -1
	for index, player := range state.Players {
		if player.ID == command.PlayerID {
			playerIndex = index
			break
		}
	}
	if playerIndex < 0 {
		return &CommandError{Code: ErrorOutOfTurn, Reason: "el jugador activo no existe en la partida"}
	}
	if last := state.Players[playerIndex].LastSequence; last != nil && command.Sequence <= *last {
		return &CommandError{Code: ErrorDuplicate, Reason: "la secuencia ya fue procesada"}
	}
	if command.UnitID != nil {
		unit, exists := state.Units[*command.UnitID]
		if !exists || unit.Owner != command.PlayerID {
			return &CommandError{Code: ErrorForeignUnit, Reason: "la unidad no pertenece al jugador"}
		}
	}
	return nil
}

func validateForApply(state model.GameState, command Command) error {
	if state.TurnDeadlineUTC != nil && command.NowMS == nil {
		return fmt.Errorf("falta ahoraMs del reloj del servidor para validar el comando")
	}
	nowMS := int64(0)
	if command.NowMS != nil {
		nowMS = *command.NowMS
	}
	return ValidateAt(state, command, nowMS)
}
