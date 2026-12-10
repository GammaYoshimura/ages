package model

type ProductionOrder struct {
	UnitType  string `json:"tipoUnidad"`
	TurnsLeft int    `json:"turnosRestantes"`
}

type Building struct {
	ID              BuildingID        `json:"id"`
	Type            string            `json:"tipo"`
	Owner           PlayerID          `json:"dueno"`
	Position        Pos               `json:"posicion"`
	Footprint       []Pos             `json:"huella"`
	Health          int               `json:"vida"`
	Complete        bool              `json:"completo"`
	ProductionQueue []ProductionOrder `json:"colaProduccion"`
}
