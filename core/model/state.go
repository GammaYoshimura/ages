package model

import "edades/core/rng"

const DefaultTurnLimitMS int64 = 60_000

type Phase string

const (
	PhaseTurn Phase = "turno"
	PhaseEnd  Phase = "fin"
)

type Config struct {
	TurnLimitMS        int64              `json:"limiteTurnoMs"`
	MovementDirections MovementDirections `json:"direccionesMovimiento,omitempty"`
	TurnCounterMode    TurnCounterMode    `json:"modoContadorTurnos,omitempty"`
}

// MovementDirections configures the grid connectivity without choosing an original-game value.
type MovementDirections uint8

const (
	FourMovementDirections  MovementDirections = 4
	EightMovementDirections MovementDirections = 8
)

type TurnCounterMode string

const (
	TurnCounterPerPlayer TurnCounterMode = "por_jugador"
	TurnCounterPerRound  TurnCounterMode = "por_ronda"
)

type GameState struct {
	Seed         uint64                  `json:"semilla"`
	RNGState     rng.State               `json:"estadoRng"`
	Turn         int                     `json:"turno"`
	ActivePlayer PlayerID                `json:"jugadorActivo"`
	Config       Config                  `json:"config"`
	Phase        Phase                   `json:"fase"`
	IDs          IDGenerator             `json:"contadorIds"`
	Map          [][]Tile                `json:"mapa"`
	Units        map[UnitID]Unit         `json:"unidades"`
	Buildings    map[BuildingID]Building `json:"edificios"`
	Players      []Player                `json:"jugadores"`
}

// NewState inicializa el estado de la partida a partir de su semilla y configuración.
func NewState(seed uint64, config Config) GameState {
	if config.TurnLimitMS == 0 {
		config.TurnLimitMS = DefaultTurnLimitMS
	}
	return GameState{
		Seed:      seed,
		RNGState:  rng.New(seed).State(),
		Config:    config,
		Phase:     PhaseTurn,
		Units:     make(map[UnitID]Unit),
		Buildings: make(map[BuildingID]Building),
	}
}
