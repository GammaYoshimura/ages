// Package match contains the in-memory state boundary for a running match.
package match

import (
	"sync"

	"edades/core/model"
)

type Match interface {
	Snapshot() model.GameState
}

type inMemoryMatch struct {
	mu    sync.RWMutex
	state model.GameState
}

func New(state model.GameState) Match {
	return &inMemoryMatch{state: state.Clone()}
}

func (match *inMemoryMatch) Snapshot() model.GameState {
	match.mu.RLock()
	defer match.mu.RUnlock()
	return match.state.Clone()
}

func (match *inMemoryMatch) setPlayers(players []model.Player, active *model.PlayerID) {
	match.mu.Lock()
	defer match.mu.Unlock()
	match.state.Players = append([]model.Player(nil), players...)
	if active != nil {
		match.state.ActivePlayer = *active
	}
}
