package match

import (
	"encoding/json"
	"fmt"
	"time"

	"edades/core/model"
)

type TurnChange struct {
	ActivePlayer model.PlayerID `json:"jugadorActivo"`
	StartUTC     time.Time      `json:"inicioUtc"`
	DeadlineUTC  time.Time      `json:"limiteUtc"`
	NowUTC       time.Time      `json:"ahoraUtc"`
}

func turnChangeEnvelope(state model.GameState, nowUTC time.Time) ([]byte, error) {
	if state.TurnDeadlineUTC == nil || state.Config.TurnLimitMS <= 0 {
		return nil, fmt.Errorf("el cambio de turno necesita un límite UTC configurado")
	}
	deadline := state.TurnDeadlineUTC.UTC()
	messageBody, err := json.Marshal(TurnChange{
		ActivePlayer: state.ActivePlayer,
		StartUTC:     deadline.Add(-time.Duration(state.Config.TurnLimitMS) * time.Millisecond),
		DeadlineUTC:  deadline,
		NowUTC:       nowUTC.UTC(),
	})
	if err != nil {
		return nil, err
	}
	return json.Marshal(Envelope{Version: ProtocolVersion, Type: "cambio_turno", Body: messageBody})
}
