package model

import (
	"maps"
	"slices"
	"time"
)

// Clone devuelve una copia del estado que se puede modificar de forma independiente.
func (state GameState) Clone() GameState {
	clone := state
	if state.TurnDeadlineUTC != nil {
		deadline := time.Time(*state.TurnDeadlineUTC)
		clone.TurnDeadlineUTC = &deadline
	}
	if state.Winner != nil {
		winner := *state.Winner
		clone.Winner = &winner
	}
	clone.Map = slices.Clone(state.Map)
	for y, row := range state.Map {
		clone.Map[y] = slices.Clone(row)
		for x, tile := range row {
			if tile.Resource != nil {
				resource := *tile.Resource
				clone.Map[y][x].Resource = &resource
			}
		}
	}

	clone.Units = maps.Clone(state.Units)
	for id, unit := range state.Units {
		if unit.Order != nil {
			order := *unit.Order
			unit.Order = &order
		}
		unit.Inventory = maps.Clone(unit.Inventory)
		clone.Units[id] = unit
	}

	clone.Buildings = maps.Clone(state.Buildings)
	for id, building := range state.Buildings {
		building.Footprint = slices.Clone(building.Footprint)
		building.ProductionQueue = slices.Clone(building.ProductionQueue)
		clone.Buildings[id] = building
	}

	clone.Players = slices.Clone(state.Players)
	for index := range clone.Players {
		player := &clone.Players[index]
		if player.LastSequence != nil {
			lastSequence := *player.LastSequence
			player.LastSequence = &lastSequence
		}
		player.Resources = maps.Clone(player.Resources)
		player.Technologies = slices.Clone(player.Technologies)
		player.Vision = slices.Clone(player.Vision)
		for y, row := range player.Vision {
			player.Vision[y] = slices.Clone(row)
		}
	}
	return clone
}
