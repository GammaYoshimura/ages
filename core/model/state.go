package model

import "edades/core/rng"

const DefaultTurnLimitMS int64 = 60_000

type Phase string

const (
	PhaseTurn Phase = "turno"
	PhaseEnd  Phase = "fin"
)

type Config struct {
	TurnLimitMS int64 `json:"limiteTurnoMs"`
}

type GameState struct {
	Seed         uint64      `json:"semilla"`
	RNGState     rng.State   `json:"estadoRng"`
	Turn         int         `json:"turno"`
	ActivePlayer PlayerID    `json:"jugadorActivo"`
	Config       Config      `json:"config"`
	Phase        Phase       `json:"fase"`
	IDs          IDGenerator `json:"contadorIds"`
}

// NewState inicializa el estado de la partida a partir de su semilla y configuración.
func NewState(seed uint64, config Config) GameState {
	if config.TurnLimitMS == 0 {
		config.TurnLimitMS = DefaultTurnLimitMS
	}
	return GameState{
		Seed:     seed,
		RNGState: rng.New(seed).State(),
		Config:   config,
		Phase:    PhaseTurn,
	}
}
