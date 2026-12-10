package data_test

import (
	"testing"

	"edades/core/data"
	"edades/core/model"
)

func TestTerrenoFixture(t *testing.T) {
	definitions, err := data.LoadRelease(fixtureFS(t))
	if err != nil {
		t.Fatal(err)
	}
	want := []model.Terrain{
		{Type: "terreno-ficticio-a", MovementCost: 1, Passable: true},
		{Type: "terreno-ficticio-b", MovementCost: 3, Passable: true, DefenseBonus: 0.25},
		{Type: "terreno-ficticio-c"},
	}
	if len(definitions.Terrains) != len(want) {
		t.Fatalf("se obtuvieron %d terrenos, se esperaban %d", len(definitions.Terrains), len(want))
	}
	for index, expected := range want {
		got, err := definitions.Terrains[index].Resolve()
		if err != nil || got != expected {
			t.Errorf("terreno %d = %+v, error %v, se esperaba %+v", index, got, err, expected)
		}
	}
}

func TestTerrenoPendiente(t *testing.T) {
	definition := model.TerrainType{ID: "terreno-pendiente"}
	if _, err := definition.Resolve(); err == nil {
		t.Fatal("se esperaba un error al resolver un terreno pendiente")
	}
}
