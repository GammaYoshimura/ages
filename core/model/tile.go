package model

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
