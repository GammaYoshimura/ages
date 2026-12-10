package world

import (
	"container/heap"
	"fmt"
	"math"

	"edades/core/model"
)

type queueNode struct {
	position model.Pos
	cost     int
}

type distanceQueue []queueNode

func (queue distanceQueue) Len() int { return len(queue) }

func (queue distanceQueue) Less(i, j int) bool {
	if queue[i].cost != queue[j].cost {
		return queue[i].cost < queue[j].cost
	}
	if queue[i].position.Y != queue[j].position.Y {
		return queue[i].position.Y < queue[j].position.Y
	}
	return queue[i].position.X < queue[j].position.X
}

func (queue distanceQueue) Swap(i, j int) { queue[i], queue[j] = queue[j], queue[i] }

func (queue *distanceQueue) Push(value any) { *queue = append(*queue, value.(queueNode)) }

func (queue *distanceQueue) Pop() any {
	old := *queue
	last := len(old) - 1
	value := old[last]
	*queue = old[:last]
	return value
}

// Dijkstra devuelve los costes mínimos desde el origen sin superar el presupuesto.
func Dijkstra(grid Grid, start model.Pos, budget int, directions Directions) (map[model.Pos]int, error) {
	return DijkstraWithPolicy(grid, start, budget, directions, DefaultPassPolicy)
}

// DijkstraWithPolicy calcula las distancias respetando la política de ocupación indicada.
func DijkstraWithPolicy(grid Grid, start model.Pos, budget int, directions Directions, policy PassPolicy) (map[model.Pos]int, error) {
	distances, _, err := shortestPaths(grid, start, budget, directions, policy)
	return distances, err
}

func shortestPaths(grid Grid, start model.Pos, budget int, directions Directions, policy PassPolicy) (map[model.Pos]int, map[model.Pos]model.Pos, error) {
	if !grid.InBounds(start) {
		return nil, nil, fmt.Errorf("origen fuera del mapa: %v", start)
	}
	if budget < 0 {
		return nil, nil, fmt.Errorf("presupuesto negativo: %d", budget)
	}
	distances := map[model.Pos]int{start: 0}
	previous := make(map[model.Pos]model.Pos)
	queue := distanceQueue{{position: start}}
	heap.Init(&queue)
	for queue.Len() != 0 {
		current := heap.Pop(&queue).(queueNode)
		if distances[current.position] != current.cost {
			continue
		}
		neighbors, err := grid.Neighbors(current.position, directions)
		if err != nil {
			return nil, nil, err
		}
		for _, next := range neighbors {
			tile := grid[next.Y][next.X]
			switch tile.Occupant.Kind {
			case model.OccupantNone:
			case model.OccupantUnit:
				if !policy.Allows(tile.Occupant) {
					continue
				}
			default:
				continue
			}
			terrain := tile.Terrain
			if !terrain.Passable {
				continue
			}
			if terrain.MovementCost < 0 {
				return nil, nil, fmt.Errorf("coste de movimiento negativo en %v: %d", next, terrain.MovementCost)
			}
			if current.cost > math.MaxInt-terrain.MovementCost {
				continue
			}
			cost := current.cost + terrain.MovementCost
			if cost > budget {
				continue
			}
			previousCost, exists := distances[next]
			if exists && previousCost <= cost {
				continue
			}
			distances[next] = cost
			previous[next] = current.position
			heap.Push(&queue, queueNode{position: next, cost: cost})
		}
	}
	return distances, previous, nil
}
