package match

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"

	"edades/core/model"
	"edades/core/world"
)

type QueryMessage struct {
	QueryID string        `json:"idConsulta"`
	Query   string        `json:"consulta"`
	UnitID  *model.UnitID `json:"idUnidad,omitempty"`
}

type ReachableTile struct {
	X    int `json:"x"`
	Y    int `json:"y"`
	Cost int `json:"coste"`
}

type QueryResponse struct {
	QueryID string          `json:"idConsulta"`
	Tiles   []ReachableTile `json:"casillas"`
}

type QueryErrorMessage struct {
	QueryID string `json:"idConsulta"`
	Code    string `json:"codigo"`
	Reason  string `json:"motivo"`
}

const QueryRateLimitCode = "LIMITE_DE_FRECUENCIA"

func QueryErrorEnvelope(queryID, code, reason string) ([]byte, error) {
	body, err := json.Marshal(QueryErrorMessage{QueryID: queryID, Code: code, Reason: reason})
	if err != nil {
		return nil, err
	}
	return json.Marshal(Envelope{Version: ProtocolVersion, Type: "error_consulta", Body: body})
}

func RegisterCoreQueries(registry *Registry) error {
	return registry.Register("consulta", func(ctx context.Context, room *Room, body json.RawMessage) (json.RawMessage, error) {
		playerID, ok := playerIDFromContext(ctx)
		if !ok {
			return nil, fmt.Errorf("falta el jugador autenticado de la conexión")
		}
		var message QueryMessage
		if err := json.Unmarshal(body, &message); err != nil {
			return nil, fmt.Errorf("decodificar consulta: %w", err)
		}
		if message.QueryID == "" {
			return nil, fmt.Errorf("falta idConsulta")
		}
		if message.Query != "alcance_unidad" || message.UnitID == nil {
			return nil, fmt.Errorf("consulta no admitida o sin idUnidad")
		}
		state := room.Game().Snapshot()
		unit, exists := state.Units[*message.UnitID]
		if !exists || unit.Owner != playerID {
			return nil, fmt.Errorf("la unidad no pertenece al jugador")
		}
		reachable, err := room.cachedReachable(*message.UnitID)
		if err != nil {
			return nil, err
		}
		tiles := make([]ReachableTile, 0, len(reachable))
		for position, cost := range reachable {
			tiles = append(tiles, ReachableTile{X: position.X, Y: position.Y, Cost: cost})
		}
		sort.Slice(tiles, func(left, right int) bool {
			if tiles[left].Y == tiles[right].Y {
				return tiles[left].X < tiles[right].X
			}
			return tiles[left].Y < tiles[right].Y
		})
		return json.Marshal(QueryResponse{QueryID: message.QueryID, Tiles: tiles})
	})
}

func (room *Room) cachedReachable(unitID model.UnitID) (map[model.Pos]int, error) {
	version := room.queryCache.currentVersion()
	state := room.Game().Snapshot()
	key := reachableCacheKey{unitID: unitID, turn: state.Turn}
	return room.queryCache.getOrCompute(version, key, func() (map[model.Pos]int, error) {
		return world.Reachable(state, unitID, world.Directions(state.Config.MovementDirections), nil)
	})
}
