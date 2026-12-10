package rules

import "edades/core/model"

func startTurn(state *model.GameState) error {
	for id, unit := range state.Units {
		if unit.Owner != state.ActivePlayer {
			continue
		}
		unit.MovementLeft = unit.MovementPerTurn
		unit.ActionsLeft = unit.ActionsPerTurn
		state.Units[id] = unit
	}
	return RunStartTurnHooks(state, nil)
}
