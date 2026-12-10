package rules

import (
	"fmt"

	"edades/core/model"
)

// NextPlayer devuelve el siguiente asiento en el orden de la partida.
func NextPlayer(state model.GameState) (model.PlayerID, error) {
	if len(state.Players) == 0 {
		return 0, fmt.Errorf("la partida no tiene jugadores")
	}
	for index, player := range state.Players {
		if player.ID == state.ActivePlayer {
			return state.Players[(index+1)%len(state.Players)].ID, nil
		}
	}
	return 0, fmt.Errorf("el jugador activo %d no está en la partida", state.ActivePlayer)
}
