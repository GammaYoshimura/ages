package model

import (
	"reflect"
	"testing"
)

func TestAddUnit(t *testing.T) {
	state := NewState(42, Config{})
	state.Map = make([][]Tile, 1)
	state.Map[0] = make([]Tile, 2)
	unit := Unit{ID: 1, Position: Pos{X: 1}}
	if err := AddUnit(&state, unit); err != nil {
		t.Fatal(err)
	}
	if got := state.Units[unit.ID]; !reflect.DeepEqual(got, unit) {
		t.Fatalf("unidad en el estado = %+v, se esperaba %+v", got, unit)
	}
	if got := state.Map[0][1].Occupant; got != (Occupant{Kind: OccupantUnit, ID: int(unit.ID)}) {
		t.Fatalf("ocupante de la casilla = %+v", got)
	}
	if err := AddUnit(&state, Unit{ID: 2, Position: unit.Position}); err == nil {
		t.Fatal("una segunda unidad no debería ocupar la misma casilla")
	}
	if _, exists := state.Units[2]; exists {
		t.Fatal("la unidad rechazada se añadió al estado")
	}
}

func TestAddBuilding(t *testing.T) {
	state := NewState(42, Config{})
	state.Map = [][]Tile{{{}, {}}}
	building := Building{ID: 3, Position: Pos{X: 1}}
	if err := AddBuilding(&state, building); err != nil {
		t.Fatal(err)
	}
	if got := state.Buildings[building.ID]; !reflect.DeepEqual(got, building) {
		t.Fatalf("edificio en el estado = %+v", got)
	}
	if got := state.Map[0][1].Occupant; got != (Occupant{Kind: OccupantBuilding, ID: int(building.ID)}) {
		t.Fatalf("ocupante de la casilla = %+v", got)
	}
}
