package rules

import (
	"fmt"

	"edades/core/model"
)

func removeDeadUnit(state *model.GameState, unitID model.UnitID) error {
	unit, exists := state.Units[unitID]
	if !exists || unit.Health > 0 {
		return fmt.Errorf("la unidad %d no está derrotada", unitID)
	}
	if unit.Position.Y < 0 || unit.Position.Y >= len(state.Map) ||
		unit.Position.X < 0 || unit.Position.X >= len(state.Map[unit.Position.Y]) {
		return fmt.Errorf("la posición de la unidad derrotada %d está fuera del mapa", unitID)
	}
	tile := &state.Map[unit.Position.Y][unit.Position.X]
	if tile.Occupant.Kind != model.OccupantUnit || tile.Occupant.ID != int(unitID) {
		return fmt.Errorf("la casilla de la unidad derrotada %d no está ocupada por ella", unitID)
	}
	tile.Occupant = model.Occupant{}
	delete(state.Units, unitID)
	return nil
}
