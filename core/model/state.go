package model

import (
	"fmt"
	"math"
	"time"

	"edades/core/rng"
)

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
	Seed            uint64                  `json:"semilla"`
	RNGState        rng.State               `json:"estadoRng"`
	Turn            int                     `json:"turno"`
	ActivePlayer    PlayerID                `json:"jugadorActivo"`
	Config          Config                  `json:"config"`
	TurnDeadlineUTC *time.Time              `json:"limiteTurnoUTC,omitempty"`
	Phase           Phase                   `json:"fase"`
	Winner          *PlayerID               `json:"ganador,omitempty"`
	IDs             IDGenerator             `json:"contadorIds"`
	Map             [][]Tile                `json:"mapa"`
	Units           map[UnitID]Unit         `json:"unidades"`
	Buildings       map[BuildingID]Building `json:"edificios"`
	Players         []Player                `json:"jugadores"`
}

// StartTurnAt fija el vencimiento UTC usando el instante Unix en milisegundos recibido.
func (state *GameState) StartTurnAt(nowMS int64) error {
	if state.Config.TurnLimitMS <= 0 || state.Config.TurnLimitMS > math.MaxInt64/int64(time.Millisecond) {
		return fmt.Errorf("límite de turno no válido: %d ms", state.Config.TurnLimitMS)
	}
	deadline := time.UnixMilli(nowMS).UTC().Add(time.Duration(state.Config.TurnLimitMS) * time.Millisecond)
	state.TurnDeadlineUTC = &deadline
	return nil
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
