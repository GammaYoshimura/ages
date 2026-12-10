package model

type Terrain struct {
	Type         string  `json:"tipo"`
	MovementCost int     `json:"costeMovimiento"`
	Passable     bool    `json:"transitable"`
	DefenseBonus float64 `json:"bonusDefensa"`
}

type Resource struct {
	Type   string `json:"tipo"`
	Amount int    `json:"cantidad"`
}

type OccupantKind string

const (
	OccupantNone     OccupantKind = ""
	OccupantUnit     OccupantKind = "unidad"
	OccupantBuilding OccupantKind = "edificio"
)

type Occupant struct {
	Kind OccupantKind `json:"tipo"`
	ID   int          `json:"id"`
}

type Tile struct {
	Terrain  Terrain   `json:"terreno"`
	Resource *Resource `json:"recurso,omitempty"`
	Occupant Occupant  `json:"ocupante"`
}
