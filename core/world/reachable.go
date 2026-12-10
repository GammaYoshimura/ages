package world

import (
	"fmt"

	"edades/core/model"
)

// Reachable devuelve el coste de llegar a cada casilla alcanzable por la unidad.
func Reachable(state model.GameState, unitID model.UnitID, directions Directions, policy PassPolicy) (map[model.Pos]int, error) {
	unit, exists := state.Units[unitID]
	if !exists {
		return nil, fmt.Errorf("unidad inexistente: %d", unitID)
	}
	if policy == nil {
		policy = DefaultPassPolicy
	}
	return DijkstraWithPolicy(Grid(state.Map), unit.Position, unit.MovementLeft, directions, policy)
}
