// Package world implementa la rejilla y el movimiento en el mapa.
package world

import (
	"fmt"

	"edades/core/model"
)

// Grid contiene las casillas ordenadas por fila y columna.
type Grid [][]model.Tile

// NewGrid crea una rejilla rectangular de casillas vacías.
func NewGrid(width, height int) (Grid, error) {
	if width < 0 || height < 0 {
		return nil, fmt.Errorf("dimensiones de rejilla no válidas: %d×%d", width, height)
	}
	grid := make(Grid, height)
	for y := range grid {
		grid[y] = make([]model.Tile, width)
	}
	return grid, nil
}

// InBounds indica si existe una casilla en la posición.
func (grid Grid) InBounds(position model.Pos) bool {
	return position.Y >= 0 && position.Y < len(grid) &&
		position.X >= 0 && position.X < len(grid[position.Y])
}

// At devuelve la casilla de la posición, si existe.
func (grid Grid) At(position model.Pos) (*model.Tile, bool) {
	if !grid.InBounds(position) {
		return nil, false
	}
	return &grid[position.Y][position.X], true
}
