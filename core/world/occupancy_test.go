package world_test

import (
	"testing"

	"edades/core/model"
	"edades/core/world"
)

func TestOcupacion(t *testing.T) {
	grid, err := world.NewGrid(2, 1)
	if err != nil {
		t.Fatal(err)
	}
	unit := model.Occupant{Kind: model.OccupantUnit, ID: 1}
	building := model.Occupant{Kind: model.OccupantBuilding, ID: 2}
	if err := grid.Occupy(model.Pos{}, unit); err != nil {
		t.Fatal(err)
	}
	if got := grid[0][0].Occupant; got != unit {
		t.Fatalf("ocupante = %+v, se esperaba %+v", got, unit)
	}
	if err := grid.Occupy(model.Pos{}, building); err == nil {
		t.Fatal("ocupar una casilla dos veces debería devolver un error")
	}
	if got := grid[0][0].Occupant; got != unit {
		t.Fatalf("el rechazo modificó el ocupante: %+v", got)
	}
	if err := grid.Occupy(model.Pos{X: 1}, building); err != nil {
		t.Fatal(err)
	}
	if got := grid[0][1].Occupant; got != building {
		t.Fatalf("ocupante = %+v, se esperaba %+v", got, building)
	}
	if err := grid.Occupy(model.Pos{X: 2}, unit); err == nil {
		t.Fatal("ocupar fuera del mapa debería devolver un error")
	}
	if err := grid.Occupy(model.Pos{}, model.Occupant{}); err == nil {
		t.Fatal("ocupar con un tipo desconocido debería devolver un error")
	}
}
