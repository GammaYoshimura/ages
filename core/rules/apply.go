// Package rules aplica los comandos recibidos por el servidor al estado de partida.
package rules

import (
	"fmt"

	"edades/core/events"
	"edades/core/model"
)

type Command struct {
	Type        string         `json:"comando"`
	PlayerID    model.PlayerID `json:"idJugador"`
	UnitID      *model.UnitID  `json:"idUnidad,omitempty"`
	Destination *model.Pos     `json:"destino,omitempty"`
	Sequence    uint64         `json:"seq"`
	NowMS       *int64         `json:"-"`
}

// Apply valida el tipo de comando y devuelve un estado aislado para mutaciones posteriores.
func Apply(state model.GameState, command Command) (model.GameState, []events.Event, error) {
	switch command.Type {
	case "MOVER":
		if err := validateForApply(state, command); err != nil {
			return state.Clone(), nil, err
		}
		return move(state, command)
	case "FINALIZAR_DIA":
		if err := validateForApply(state, command); err != nil {
			return state.Clone(), nil, err
		}
		return finalize(state, command)
	default:
		return state.Clone(), nil, fmt.Errorf("comando desconocido: %q", command.Type)
	}
}
