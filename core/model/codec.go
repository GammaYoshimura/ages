package model

import (
	"encoding/json"
	"fmt"
)

const snapshotVersion = 1

type snapshot struct {
	Version int        `json:"version"`
	State   *GameState `json:"estado"`
}

// EncodeState codifica una instantánea del estado como JSON versionado.
func EncodeState(state GameState) ([]byte, error) {
	encoded, err := json.Marshal(snapshot{Version: snapshotVersion, State: &state})
	if err != nil {
		return nil, fmt.Errorf("codificar instantánea: %w", err)
	}
	return encoded, nil
}

// DecodeState restaura una instantánea de una versión de formato compatible.
func DecodeState(encoded []byte) (GameState, error) {
	var saved snapshot
	if err := json.Unmarshal(encoded, &saved); err != nil {
		return GameState{}, fmt.Errorf("decodificar instantánea: %w", err)
	}
	if saved.Version != snapshotVersion {
		return GameState{}, fmt.Errorf("versión de instantánea no admitida: %d", saved.Version)
	}
	if saved.State == nil {
		return GameState{}, fmt.Errorf("falta el estado de la instantánea")
	}
	return *saved.State, nil
}
