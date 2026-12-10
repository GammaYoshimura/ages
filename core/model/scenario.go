package model

import "fmt"

// AddUnit coloca la unidad en el estado y ocupa su casilla.
func AddUnit(state *GameState, unit Unit) error {
	if _, exists := state.Units[unit.ID]; exists {
		return fmt.Errorf("la unidad %d ya existe", unit.ID)
	}
	tile, ok := scenarioTile(state, unit.Position)
	if !ok {
		return fmt.Errorf("posición de unidad fuera del mapa: %v", unit.Position)
	}
	if tile.Occupant.Kind != "" {
		return fmt.Errorf("la casilla %v ya está ocupada", unit.Position)
	}
	tile.Occupant = Occupant{Kind: OccupantUnit, ID: int(unit.ID)}
	state.Units[unit.ID] = unit
	return nil
}

// AddBuilding coloca el edificio en el estado y ocupa su casilla.
func AddBuilding(state *GameState, building Building) error {
	if _, exists := state.Buildings[building.ID]; exists {
		return fmt.Errorf("el edificio %d ya existe", building.ID)
	}
	tile, ok := scenarioTile(state, building.Position)
	if !ok {
		return fmt.Errorf("posición de edificio fuera del mapa: %v", building.Position)
	}
	if tile.Occupant.Kind != "" {
		return fmt.Errorf("la casilla %v ya está ocupada", building.Position)
	}
	tile.Occupant = Occupant{Kind: OccupantBuilding, ID: int(building.ID)}
	state.Buildings[building.ID] = building
	return nil
}

func scenarioTile(state *GameState, position Pos) (*Tile, bool) {
	if state == nil || position.Y < 0 || position.Y >= len(state.Map) ||
		position.X < 0 || position.X >= len(state.Map[position.Y]) {
		return nil, false
	}
	return &state.Map[position.Y][position.X], true
}
