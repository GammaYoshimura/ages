// Package events define los eventos que el servidor difunde a los clientes.
package events

import "edades/core/model"

type Type string

const (
	UnitMoved   Type = "UNIDAD_MOVIDA"
	TurnChanged Type = "CAMBIO_TURNO"
	MatchEnded  Type = "FIN_PARTIDA"
)

type Event struct {
	Type         Type            `json:"evento"`
	UnitID       model.UnitID    `json:"idUnidad,omitempty"`
	ActivePlayer *model.PlayerID `json:"jugadorActivo,omitempty"`
	Winner       *model.PlayerID `json:"ganador,omitempty"`
	From         model.Pos       `json:"origen"`
	To           model.Pos       `json:"destino"`
	Path         []model.Pos     `json:"camino,omitempty"`
}
