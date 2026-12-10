package world

import "edades/core/model"

// PassPolicy decide si el movimiento puede atravesar la casilla ocupada.
type PassPolicy interface {
	Allows(model.Occupant) bool
}

// BlockUnits permite pasar por terreno vacío y bloquea unidades y edificios.
type BlockUnits struct{}

func (BlockUnits) Allows(occupant model.Occupant) bool {
	return occupant.Kind == model.OccupantNone
}

var DefaultPassPolicy PassPolicy = BlockUnits{}

// AllowAll permite pasar por cualquier ocupante para escenarios configurables.
type AllowAll struct{}

func (AllowAll) Allows(model.Occupant) bool { return true }
