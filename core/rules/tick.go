package rules

import (
	"edades/core/events"
	"edades/core/model"
)

// Tick expires the active turn when nowMS, a Unix timestamp in milliseconds, reaches its deadline.
func Tick(state model.GameState, nowMS int64) (model.GameState, []events.Event, error) {
	if state.Phase != model.PhaseTurn || state.TurnDeadlineUTC == nil || nowMS < state.TurnDeadlineUTC.UnixMilli() {
		return state.Clone(), nil, nil
	}
	result, emitted, err := advanceTurn(state, state.ActivePlayer, nil)
	if err != nil {
		return state.Clone(), nil, err
	}
	if err := result.StartTurnAt(nowMS); err != nil {
		return state.Clone(), nil, err
	}
	return result, emitted, nil
}
