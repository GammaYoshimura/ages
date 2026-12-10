package model

import "testing"

func TestZeroValues(t *testing.T) {
	var tile Tile
	if tile.Occupant.Kind != OccupantNone || tile.Resource != nil {
		t.Fatalf("casilla vacía con ocupante o recurso: %+v", tile)
	}
	var unit Unit
	if unit.Order != nil || len(unit.Inventory) != 0 {
		t.Fatalf("unidad vacía con orden o inventario: %+v", unit)
	}
	var building Building
	if building.Complete || len(building.Footprint) != 0 || len(building.ProductionQueue) != 0 {
		t.Fatalf("edificio vacío con construcción completa, huella o cola: %+v", building)
	}
	var player Player
	if len(player.Resources) != 0 || len(player.Technologies) != 0 || len(player.Vision) != 0 {
		t.Fatalf("jugador vacío con recursos, tecnologías o visión: %+v", player)
	}

	state := NewState(42, Config{})
	state.Units[1] = Unit{ID: 1}
	state.Buildings[2] = Building{ID: 2}
	if len(state.Units) != 1 || len(state.Buildings) != 1 {
		t.Fatal("los registros de entidades del estado inicial no admitieron inserciones")
	}
}
