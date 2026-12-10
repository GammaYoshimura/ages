package world

import (
	"fmt"

	"edades/core/model"
)

// Occupy coloca una unidad o un edificio en una casilla libre.
func (grid Grid) Occupy(position model.Pos, occupant model.Occupant) error {
	tile, ok := grid.At(position)
	if !ok {
		return fmt.Errorf("posición fuera del mapa: %v", position)
	}
	if occupant.Kind != model.OccupantUnit && occupant.Kind != model.OccupantBuilding {
		return fmt.Errorf("tipo de ocupante no válido: %q", occupant.Kind)
	}
	if tile.Occupant.Kind != model.OccupantNone {
		return fmt.Errorf("la casilla %v ya está ocupada", position)
	}
	tile.Occupant = occupant
	return nil
}
