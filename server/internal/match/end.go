package match

import (
	"encoding/json"
	"fmt"

	"edades/core/events"
)

type MatchEndedMessage struct {
	Winner int    `json:"ganador"`
	Reason string `json:"motivo"`
}

func matchEndedEnvelope(emitted events.Event) ([]byte, error) {
	if emitted.Winner == nil {
		return nil, fmt.Errorf("el evento de fin de partida no incluye ganador")
	}
	body, err := json.Marshal(MatchEndedMessage{Winner: int(*emitted.Winner), Reason: "rendirse"})
	if err != nil {
		return nil, err
	}
	return json.Marshal(Envelope{Version: ProtocolVersion, Type: "fin_partida", Body: body})
}
