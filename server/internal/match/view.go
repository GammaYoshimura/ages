package match

import (
	"encoding/json"

	"edades/core/model"
)

type CompleteState struct {
	MatchID       string          `json:"partidaId"`
	StateSequence uint64          `json:"seqEstado"`
	State         model.GameState `json:"estado"`
}

// View returns an isolated identity view until visibility rules are defined.
func View(state model.GameState, _ model.PlayerID) model.GameState {
	return state.Clone()
}

func CompleteStateMessage(matchID string, stateSequence uint64, state model.GameState, player model.PlayerID) ([]byte, error) {
	body, err := json.Marshal(CompleteState{
		MatchID:       matchID,
		StateSequence: stateSequence,
		State:         View(state, player),
	})
	if err != nil {
		return nil, err
	}
	return json.Marshal(Envelope{Version: ProtocolVersion, Type: "estado_completo", Body: body})
}
