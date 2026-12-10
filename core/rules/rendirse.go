package rules

import (
	"fmt"

	"edades/core/events"
	"edades/core/model"
)

func surrender(state model.GameState, command Command) (model.GameState, []events.Event, error) {
	var winner model.PlayerID
	rivals := 0
	for _, player := range state.Players {
		if player.ID == command.PlayerID {
			continue
		}
		winner = player.ID
		rivals++
	}
	if rivals != 1 {
		return state.Clone(), nil, fmt.Errorf("RENDIRSE requiere un único rival; hay %d", rivals)
	}

	result := state.Clone()
	result.Phase = model.PhaseEnd
	result.TurnDeadlineUTC = nil
	result.Winner = &winner
	for index := range result.Players {
		if result.Players[index].ID == command.PlayerID {
			sequence := command.Sequence
			result.Players[index].LastSequence = &sequence
			break
		}
	}
	return result, []events.Event{{Type: events.MatchEnded, Winner: &winner}}, nil
}
