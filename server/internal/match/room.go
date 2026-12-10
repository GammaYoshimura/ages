package match

import (
	"fmt"

	"edades/core/model"
)

type Seat struct {
	Number   int
	PlayerID *model.PlayerID
}

type Room struct {
	game  Match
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
	return &Room{game: New(state), seats: seats}, nil
}

func (room *Room) Game() Match {
	return room.game
}

func (room *Room) Seats() []Seat {
	seats := append([]Seat(nil), room.seats...)
	for index, seat := range seats {
		if seat.PlayerID != nil {
			playerID := *seat.PlayerID
			seats[index].PlayerID = &playerID
		}
	}
	return seats
}
