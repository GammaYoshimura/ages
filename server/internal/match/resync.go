package match

import (
	"fmt"

	"edades/core/model"
)

type ResyncRequest struct {
	MatchID       string `json:"partidaId"`
	StateSequence uint64 `json:"seqEstado"`
}

func (room *Room) ResyncMessage(request ResyncRequest, player model.PlayerID) ([]byte, bool, error) {
	if request.MatchID != room.matchID {
		return nil, false, fmt.Errorf("la solicitud no corresponde a esta partida")
	}
	room.mu.Lock()
	sequence := room.sequence
	room.mu.Unlock()
	if request.StateSequence == sequence {
		return nil, false, nil
	}
	message, err := CompleteStateMessage(room.matchID, sequence, room.Game().Snapshot(), player)
	return message, err == nil, err
}
