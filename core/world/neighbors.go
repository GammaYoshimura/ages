package world

import (
	"fmt"

	"edades/core/model"
)

type Directions = model.MovementDirections

const (
	FourDirections  Directions = model.FourMovementDirections
	EightDirections Directions = model.EightMovementDirections
)

var orthogonalOffsets = [...]model.Pos{
	{X: 0, Y: -1},
	{X: -1, Y: 0},
	{X: 1, Y: 0},
	{X: 0, Y: 1},
}

var diagonalOffsets = [...]model.Pos{
	{X: -1, Y: -1},
	{X: 1, Y: -1},
	{X: -1, Y: 1},
	{X: 1, Y: 1},
}

// Neighbors devuelve las casillas adyacentes válidas según la configuración recibida.
func (grid Grid) Neighbors(position model.Pos, directions Directions) ([]model.Pos, error) {
	if directions != FourDirections && directions != EightDirections {
		return nil, fmt.Errorf("número de direcciones no admitido: %d", directions)
	}
	if !grid.InBounds(position) {
		return nil, nil
	}
	offsets := orthogonalOffsets[:]
	if directions == EightDirections {
		offsets = append(offsets, diagonalOffsets[:]...)
	}
	neighbors := make([]model.Pos, 0, directions)
	for _, offset := range offsets {
		candidate := model.Pos{X: position.X + offset.X, Y: position.Y + offset.Y}
		if grid.InBounds(candidate) {
			neighbors = append(neighbors, candidate)
		}
	}
	return neighbors, nil
}
