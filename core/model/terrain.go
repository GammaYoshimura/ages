package model

import "fmt"

type TerrainType struct {
	ID           string   `json:"id"`
	MovementCost *int     `json:"costeMovimiento"`
	Passable     *bool    `json:"transitable"`
	DefenseBonus *float64 `json:"bonusDefensa"`
}

type Terrain struct {
	Type         string  `json:"tipo"`
	MovementCost int     `json:"costeMovimiento"`
	Passable     bool    `json:"transitable"`
	DefenseBonus float64 `json:"bonusDefensa"`
}

// Resolve obtiene el terreno de una casilla a partir de su definición completa.
func (definition TerrainType) Resolve() (Terrain, error) {
	if definition.ID == "" || definition.MovementCost == nil || definition.Passable == nil || definition.DefenseBonus == nil {
		return Terrain{}, fmt.Errorf("definición de terreno incompleta: %q", definition.ID)
	}
	return Terrain{
		Type:         definition.ID,
		MovementCost: *definition.MovementCost,
		Passable:     *definition.Passable,
		DefenseBonus: *definition.DefenseBonus,
	}, nil
}
