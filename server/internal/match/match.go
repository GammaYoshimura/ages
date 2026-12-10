// Package match contains the in-memory state boundary for a running match.
package match

import "edades/core/model"

type Match interface {
	Snapshot() model.GameState
}

type inMemoryMatch struct {
	state model.GameState
}

func New(state model.GameState) Match {
	return &inMemoryMatch{state: state.Clone()}
}

func (match *inMemoryMatch) Snapshot() model.GameState {
	return match.state.Clone()
}
