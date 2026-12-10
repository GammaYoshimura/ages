package rules

import (
	"edades/core/events"
	"edades/core/model"
)

func finalize(state model.GameState, command Command) (model.GameState, []events.Event, error) {
	next, err := NextPlayer(state)
	if err != nil {
		return state.Clone(), nil, err
	}
	result := state.Clone()
	result.ActivePlayer = next
	for index := range result.Players {
		if result.Players[index].ID == command.PlayerID {
			sequence := command.Sequence
			result.Players[index].LastSequence = &sequence
			break
		}
	}
	return result, []events.Event{{Type: events.TurnChanged, ActivePlayer: &next}}, nil
}
