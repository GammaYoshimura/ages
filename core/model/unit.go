package model

type PersistentOrder struct {
	Kind string `json:"tipo"`
}

type Unit struct {
	ID              UnitID           `json:"id"`
	Type            string           `json:"tipo"`
	Owner           PlayerID         `json:"dueno"`
	Position        Pos              `json:"posicion"`
	Health          int              `json:"vida"`
	MaxHealth       int              `json:"vidaMaxima"`
	MovementPerTurn int              `json:"puntosMovimiento"`
	MovementLeft    int              `json:"movimientoRestante"`
	ActionsPerTurn  int              `json:"accionesPorTurno"`
	ActionsLeft     int              `json:"accionesRestantes"`
	Order           *PersistentOrder `json:"ordenPersistente,omitempty"`
	Inventory       map[string]int   `json:"inventario"`
}
