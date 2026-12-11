// Package events define los eventos que el servidor difunde a los clientes.
package events

import "edades/core/model"

type Type string

const (
	UnitMoved   Type = "UNIDAD_MOVIDA"
	Damage      Type = "DAÑO"
	UnitDied    Type = "UNIDAD_MUERTA"
	TurnChanged Type = "CAMBIO_TURNO"
	MatchEnded  Type = "FIN_PARTIDA"
)

type Event struct {
	Type           Type            `json:"evento"`
	UnitID         model.UnitID    `json:"idUnidad,omitempty"`
	AttackerID     *model.UnitID   `json:"idAtacante,omitempty"`
	TargetID       *model.UnitID   `json:"idObjetivo,omitempty"`
	AppliedDamage  *int            `json:"daño,omitempty"`
	ActionConsumed bool            `json:"accionConsumida,omitempty"`
	ActivePlayer   *model.PlayerID `json:"jugadorActivo,omitempty"`
	Winner         *model.PlayerID `json:"ganador,omitempty"`
	From           *model.Pos      `json:"origen,omitempty"`
	To             *model.Pos      `json:"destino,omitempty"`
	Path           []model.Pos     `json:"camino,omitempty"`
}
