package match

import (
	"fmt"
	"strings"
	"sync"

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
	mu    sync.Mutex
	game  *inMemoryMatch
	seats []Seat
}

func NewRoom(state model.GameState, seatCount int) (*Room, error) {
	if seatCount < 1 {
		return nil, fmt.Errorf("una sala necesita al menos un asiento")
	}
	seats := make([]Seat, seatCount)
	for index := range seats {
		seats[index].Number = index
	}
	return &Room{game: &inMemoryMatch{state: state.Clone()}, seats: seats}, nil
}

func (room *Room) Game() Match {
	return room.game
}

func (room *Room) apply(command rules.Command) ([]events.Event, error) {
	return room.game.apply(command)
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
	joined := *seat
	playerID := *seat.PlayerID
	joined.PlayerID = &playerID
	joined.testToken = ""
	return joined, nil
}
