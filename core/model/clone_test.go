package model

import (
	"reflect"
	"testing"
)

func TestCloneIndependiente(t *testing.T) {
	original := cloneFixture()
	cloned := original.Clone()
	if !reflect.DeepEqual(original, cloned) {
		t.Fatal("el clon inicial tiene un contenido distinto")
	}

	cloned.Map[0][0].Terrain.Type = "otro"
	cloned.Map[0][0].Resource.Amount++
	cloned.Map[1] = nil
	cloned.Units[1].Inventory["recurso-ficticio"]++
	cloned.Units[1].Order.Kind = "otra"
	cloned.Units[2] = Unit{ID: 2}
	cloned.Buildings[3].Footprint[0].X++
	cloned.Buildings[3].ProductionQueue[0].TurnsLeft--
	cloned.Buildings[4] = Building{ID: 4}
	cloned.Players[0].Age = "otra"
	cloned.Players[0].Resources["recurso-ficticio"]++
	cloned.Players[0].Technologies[0] = "otra"
	cloned.Players[0].Vision[0][0] = false
	cloned.Players[0].Vision[1] = nil

	if !reflect.DeepEqual(original, cloneFixture()) {
		t.Fatalf("modificar el clon alteró el original: %+v", original)
	}
}

func TestCloneEstadoCero(t *testing.T) {
	var zero GameState
	if !reflect.DeepEqual(zero, zero.Clone()) {
		t.Fatal("el clon debe conservar los campos nil del estado cero")
	}
}

func cloneFixture() GameState {
	state := NewState(42, Config{})
	state.Map = [][]Tile{
		{{Terrain: Terrain{Type: "terreno-ficticio"}, Resource: &Resource{Type: "recurso-ficticio", Amount: 3}}},
		{{}},
	}
	state.Units[1] = Unit{
		ID:        1,
		Order:     &PersistentOrder{Kind: "orden-ficticia"},
		Inventory: map[string]int{"recurso-ficticio": 4},
	}
	state.Buildings[3] = Building{
		ID:              3,
		Footprint:       []Pos{{X: 2, Y: 3}},
		ProductionQueue: []ProductionOrder{{UnitType: "unidad-ficticia", TurnsLeft: 2}},
	}
	state.Players = []Player{{
		Age:          "edad-ficticia",
		Resources:    map[string]int{"recurso-ficticio": 5},
		Technologies: []string{"tecnologia-ficticia"},
		Vision:       [][]bool{{true}, {false}},
	}}
	return state
}
