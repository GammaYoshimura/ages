package world

import (
	"fmt"

	"edades/core/model"
)

// Path devuelve la ruta de coste mínimo y su coste real dentro del presupuesto.
func Path(grid Grid, start, destination model.Pos, budget int, directions Directions, policy PassPolicy) ([]model.Pos, int, error) {
	if policy == nil {
		policy = DefaultPassPolicy
	}
	distances, previous, err := shortestPaths(grid, start, budget, directions, policy)
	if err != nil {
		return nil, 0, err
	}
	cost, reachable := distances[destination]
	if !reachable {
		return nil, 0, fmt.Errorf("destino inalcanzable: %v", destination)
	}
	path := []model.Pos{destination}
	for current := destination; current != start; {
		parent, exists := previous[current]
		if !exists {
			return nil, 0, fmt.Errorf("falta el predecesor de %v", current)
		}
		path = append(path, parent)
		current = parent
	}
	for left, right := 0, len(path)-1; left < right; left, right = left+1, right-1 {
		path[left], path[right] = path[right], path[left]
	}
	return path, cost, nil
}
