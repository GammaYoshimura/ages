package rules

import (
	"fmt"

	"edades/core/events"
	"edades/core/model"
)

func finalize(state model.GameState, command Command) (model.GameState, []events.Event, error) {
	return advanceTurn(state, command.PlayerID, &command.Sequence, command.NowMS)
}

func advanceTurn(state model.GameState, playerID model.PlayerID, sequence *uint64, nowMS *int64) (model.GameState, []events.Event, error) {
	next, err := NextPlayer(state)
	if err != nil {
		return state.Clone(), nil, err
	}
	if state.Config.TurnCounterMode != model.TurnCounterPerPlayer && state.Config.TurnCounterMode != model.TurnCounterPerRound {
		return state.Clone(), nil, fmt.Errorf("modo de contador de turnos no configurado: %q", state.Config.TurnCounterMode)
	}
	activeIndex := -1
	for index, player := range state.Players {
		if player.ID == playerID {
			activeIndex = index
			break
		}
	}
	result := state.Clone()
	result.ActivePlayer = next
	if err := startTurn(&result); err != nil {
		return state.Clone(), nil, err
	}
	if nowMS != nil {
		if err := result.StartTurnAt(*nowMS); err != nil {
			return state.Clone(), nil, err
		}
	}
	for index := range result.Players {
		if result.Players[index].ID == playerID && sequence != nil {
			acceptedSequence := *sequence
			result.Players[index].LastSequence = &acceptedSequence
		}
	}
	if state.Config.TurnCounterMode == model.TurnCounterPerPlayer || activeIndex == len(state.Players)-1 {
		result.Turn++
	}
	return result, []events.Event{{Type: events.TurnChanged, ActivePlayer: &next}}, nil
}
