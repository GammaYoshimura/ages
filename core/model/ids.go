// Package model contiene los tipos que representan el estado de la partida.
package model

type UnitID int

type BuildingID int

type PlayerID int

type Pos struct {
	X int `json:"x"`
	Y int `json:"y"`
}
