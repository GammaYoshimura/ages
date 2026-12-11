package model

import (
	"errors"
	"math"
	"strings"
)

var (
	ErrInvalidResourceAmount = errors.New("el recurso y la cantidad deben ser válidos")
	ErrInsufficientResources = errors.New("saldo de recursos insuficiente")
	ErrResourceOverflow      = errors.New("el saldo de recursos excede el límite entero")
)

type Player struct {
	ID           PlayerID       `json:"id"`
	LastSequence *uint64        `json:"ultimaSecuencia,omitempty"`
	Resources    map[string]int `json:"recursos"`
	Age          string         `json:"edad"`
	Technologies []string       `json:"tecnologias"`
	Vision       [][]bool       `json:"vision"`
}

// AddResource adds a positive amount of a catalogued resource to the player.
func (player *Player) AddResource(resourceID string, amount int) error {
	if player == nil || strings.TrimSpace(resourceID) == "" || amount <= 0 {
		return ErrInvalidResourceAmount
	}
	current := player.Resources[resourceID]
	if current < 0 {
		return ErrInvalidResourceAmount
	}
	if current > math.MaxInt-amount {
		return ErrResourceOverflow
	}
	if player.Resources == nil {
		player.Resources = make(map[string]int)
	}
	player.Resources[resourceID] = current + amount
	return nil
}

// RemoveResource subtracts a positive amount when the player has sufficient balance.
func (player *Player) RemoveResource(resourceID string, amount int) error {
	if player == nil || strings.TrimSpace(resourceID) == "" || amount <= 0 {
		return ErrInvalidResourceAmount
	}
	current := player.Resources[resourceID]
	if current < 0 {
		return ErrInvalidResourceAmount
	}
	if current < amount {
		return ErrInsufficientResources
	}
	player.Resources[resourceID] = current - amount
	return nil
}
