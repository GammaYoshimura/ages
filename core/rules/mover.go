package rules

import (
	"edades/core/events"
	"edades/core/model"
	"edades/core/world"
)

func move(state model.GameState, command Command) (model.GameState, []events.Event, error) {
	if command.UnitID == nil {
		return state.Clone(), nil, &CommandError{Code: ErrorUnreachable, Reason: "falta el identificador de unidad"}
	}
	if command.Destination == nil {
		return state.Clone(), nil, &CommandError{Code: ErrorUnreachable, Reason: "falta el destino"}
	}

	unit := state.Units[*command.UnitID]
	directions := world.Directions(state.Config.MovementDirections)
	path, cost, err := world.Path(world.Grid(state.Map), unit.Position, *command.Destination, unit.MovementLeft, directions, nil)
	if err != nil {
		return state.Clone(), nil, &CommandError{Code: ErrorUnreachable, Reason: err.Error()}
	}

	result := state.Clone()
	updated := result.Units[*command.UnitID]
	origin := updated.Position
	if origin != *command.Destination {
		result.Map[origin.Y][origin.X].Occupant = model.Occupant{}
		result.Map[command.Destination.Y][command.Destination.X].Occupant = model.Occupant{
			Kind: model.OccupantUnit,
			ID:   int(updated.ID),
		}
		updated.Position = *command.Destination
	}
	updated.MovementLeft -= cost
	result.Units[*command.UnitID] = updated
	for index := range result.Players {
		if result.Players[index].ID == command.PlayerID {
			sequence := command.Sequence
			result.Players[index].LastSequence = &sequence
			break
		}
	}
	from := origin
	to := *command.Destination
	return result, []events.Event{{
		Type:   events.UnitMoved,
		UnitID: updated.ID,
		From:   &from,
		To:     &to,
		Path:   path,
	}}, nil
}
