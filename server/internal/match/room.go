package match

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"sync"
	"time"

	"edades/core/events"
	"edades/core/model"
	"edades/core/rules"
)

type Seat struct {
	Number    int
	PlayerID  *model.PlayerID
	Occupied  bool
	testToken string
}

type Room struct {
	mu             sync.Mutex
	game           *inMemoryMatch
	matchID        string
	seats          []Seat
	sequence       uint64
	nextSubscriber uint64
	subscribers    map[uint64]func(context.Context, []byte) error
	turnClock      *TurnClock
	queryCache     *reachableCache
}

func NewRoom(state model.GameState, seatCount int) (*Room, error) {
	return newRoom("", state, seatCount)
}

func NewRoomWithID(matchID string, state model.GameState, seatCount int) (*Room, error) {
	if strings.TrimSpace(matchID) == "" {
		return nil, fmt.Errorf("el identificador de partida no puede estar vacío")
	}
	return newRoom(matchID, state, seatCount)
}

func newRoom(matchID string, state model.GameState, seatCount int) (*Room, error) {
	if seatCount < 1 {
		return nil, fmt.Errorf("una sala necesita al menos un asiento")
	}
	seats := make([]Seat, seatCount)
	for index := range seats {
		seats[index].Number = index
	}
	return &Room{game: &inMemoryMatch{state: state.Clone()}, matchID: matchID, seats: seats, subscribers: make(map[uint64]func(context.Context, []byte) error), queryCache: newReachableCache()}, nil
}

func (room *Room) Game() Match {
	return room.game
}

func (room *Room) CompleteStateMessage(player model.PlayerID) ([]byte, error) {
	room.mu.Lock()
	sequence := room.sequence
	room.mu.Unlock()
	return CompleteStateMessage(room.matchID, sequence, room.game.Snapshot(), player)
}

func (room *Room) apply(command rules.Command) ([]events.Event, error) {
	emitted, err := room.game.apply(command)
	if err == nil {
		room.queryCache.invalidate()
	}
	return emitted, err
}

func (room *Room) SubscribeEvents(write func(context.Context, []byte) error) func() {
	room.mu.Lock()
	room.nextSubscriber++
	subscriberID := room.nextSubscriber
	room.subscribers[subscriberID] = write
	room.mu.Unlock()
	return func() {
		room.mu.Lock()
		delete(room.subscribers, subscriberID)
		room.mu.Unlock()
	}
}

func (room *Room) BroadcastEvents(ctx context.Context, emitted []events.Event) error {
	if len(emitted) == 0 {
		return nil
	}
	room.mu.Lock()
	room.sequence++
	sequence := room.sequence
	turnClock := room.turnClock
	subscribers := make([]func(context.Context, []byte) error, 0, len(room.subscribers))
	for _, write := range room.subscribers {
		subscribers = append(subscribers, write)
	}
	room.mu.Unlock()
	body, err := json.Marshal(struct {
		StateSequence uint64         `json:"seqEstado"`
		Events        []events.Event `json:"eventos"`
	}{StateSequence: sequence, Events: emitted})
	if err != nil {
		return err
	}
	message, err := json.Marshal(Envelope{Version: ProtocolVersion, Type: "eventos", Body: body})
	if err != nil {
		return err
	}
	for _, write := range subscribers {
		_ = write(ctx, message)
	}
	for _, emittedEvent := range emitted {
		if emittedEvent.Type == events.MatchEnded {
			if turnClock != nil {
				turnClock.Stop()
			}
			endMessage, err := matchEndedEnvelope(emittedEvent)
			if err != nil {
				return err
			}
			for _, write := range subscribers {
				_ = write(ctx, endMessage)
			}
			continue
		}
		if emittedEvent.Type != events.TurnChanged {
			continue
		}
		turnMessage, err := turnChangeEnvelope(room.game.Snapshot(), time.Now().UTC())
		if err != nil {
			return err
		}
		for _, write := range subscribers {
			_ = write(ctx, turnMessage)
		}
		if turnClock != nil {
			if err := turnClock.Arm(); err != nil {
				return err
			}
		}
	}
	return nil
}

func (room *Room) SetTurnClock(clock *TurnClock) {
	room.mu.Lock()
	room.turnClock = clock
	room.mu.Unlock()
}

func (room *Room) tick(nowMS int64) ([]events.Event, error) {
	emitted, err := room.game.tick(nowMS)
	if err == nil && len(emitted) > 0 {
		room.queryCache.invalidate()
	}
	return emitted, err
}

func (room *Room) Seats() []Seat {
	room.mu.Lock()
	defer room.mu.Unlock()
	seats := append([]Seat(nil), room.seats...)
	for index, seat := range seats {
		if seat.PlayerID != nil {
			playerID := *seat.PlayerID
			seats[index].PlayerID = &playerID
		}
	}
	return seats
}

func (room *Room) RegisterTestToken(seatNumber int, playerID model.PlayerID, token string) error {
	room.mu.Lock()
	defer room.mu.Unlock()
	if seatNumber < 0 || seatNumber >= len(room.seats) {
		return fmt.Errorf("asiento fuera de rango: %d", seatNumber)
	}
	if strings.TrimSpace(token) == "" {
		return fmt.Errorf("el token de prueba no puede estar vacío")
	}
	for index, seat := range room.seats {
		if index != seatNumber && (seat.testToken == token || seat.PlayerID != nil && *seat.PlayerID == playerID) {
			return fmt.Errorf("el token o el jugador ya está asignado a otro asiento")
		}
	}
	seat := &room.seats[seatNumber]
	if seat.Occupied {
		return fmt.Errorf("el asiento %d ya está ocupado", seatNumber)
	}
	player := playerID
	seat.PlayerID = &player
	seat.testToken = token
	return nil
}

func (room *Room) Join(token string) (Seat, error) {
	room.mu.Lock()
	defer room.mu.Unlock()
	if token == "" {
		return Seat{}, fmt.Errorf("falta el token de prueba")
	}
	seatIndex := -1
	for index, seat := range room.seats {
		if seat.testToken == token {
			seatIndex = index
			break
		}
	}
	if seatIndex < 0 {
		return Seat{}, fmt.Errorf("token de prueba desconocido")
	}
	seat := &room.seats[seatIndex]
	if seat.Occupied {
		return Seat{}, fmt.Errorf("el asiento %d ya está ocupado", seat.Number)
	}
	seat.Occupied = true
	players := make([]model.Player, 0, len(room.seats))
	allOccupied := true
	for _, current := range room.seats {
		if !current.Occupied || current.PlayerID == nil {
			allOccupied = false
			continue
		}
		players = append(players, model.Player{ID: *current.PlayerID})
	}
	var active *model.PlayerID
	if allOccupied && len(players) > 0 {
		firstPlayer := players[0].ID
		active = &firstPlayer
	}
	room.game.setPlayers(players, active)
	if allOccupied {
		if err := room.game.startTurn(time.Now().UnixMilli()); err != nil {
			return Seat{}, err
		}
	}
	joined := *seat
	playerID := *seat.PlayerID
	joined.PlayerID = &playerID
	joined.testToken = ""
	return joined, nil
}
