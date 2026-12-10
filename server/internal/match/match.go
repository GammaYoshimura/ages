// Package match contains the in-memory state boundary for a running match.
package match

import (
	"edades/core/events"
	"sync"

	"edades/core/model"
	"edades/core/rules"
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

func (match *inMemoryMatch) apply(command rules.Command) ([]events.Event, error) {
	match.mu.Lock()
	defer match.mu.Unlock()
	result, emitted, err := rules.Apply(match.state, command)
	if err != nil {
		return nil, err
	}
	match.state = result
	return emitted, nil
}

func (match *inMemoryMatch) tick(nowMS int64) ([]events.Event, error) {
	match.mu.Lock()
	defer match.mu.Unlock()
	result, emitted, err := rules.Tick(match.state, nowMS)
	if err != nil {
		return nil, err
	}
	match.state = result
	return emitted, nil
}

func (match *inMemoryMatch) startTurn(nowMS int64) error {
	match.mu.Lock()
	defer match.mu.Unlock()
	return match.state.StartTurnAt(nowMS)
}

func (match *inMemoryMatch) setPlayers(players []model.Player, active *model.PlayerID) {
	match.mu.Lock()
	defer match.mu.Unlock()
	match.state.Players = append([]model.Player(nil), players...)
	if active != nil {
		match.state.ActivePlayer = *active
	}
}
