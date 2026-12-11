package match

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"

	"edades/core/data"
	"edades/core/model"
	"edades/core/rules"
	"edades/core/world"
)

type QueryMessage struct {
	QueryID  string        `json:"idConsulta"`
	Query    string        `json:"consulta"`
	UnitID   *model.UnitID `json:"idUnidad,omitempty"`
	TargetID *model.UnitID `json:"idObjetivo,omitempty"`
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

type TargetsQueryResponse struct {
	QueryID string         `json:"idConsulta"`
	Targets []model.UnitID `json:"objetivos"`
}

type DamageEstimateQueryResponse struct {
	QueryID       string `json:"idConsulta"`
	DamageMinimum int    `json:"dañoMinimo"`
	DamageMaximum int    `json:"dañoMaximo"`
}

type CombatQueryData struct {
	Definition data.CombatDefinition
	Advantages data.AdvantageTable
	Units      map[string]data.UnitType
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
	return RegisterCoreQueriesWithCombat(registry, nil)
}

func RegisterCoreQueriesWithCombat(registry *Registry, combat *CombatQueryData) error {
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
		state := room.Game().Snapshot()
		switch message.Query {
		case "alcance_unidad":
			unit, err := queryUnit(&state, playerID, message.UnitID)
			if err != nil {
				return nil, err
			}
			reachable, err := room.cachedReachable(unit.ID)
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
		case "objetivos_unidad":
			attacker, err := queryUnit(&state, playerID, message.UnitID)
			if err != nil {
				return nil, err
			}
			if combat == nil {
				return nil, fmt.Errorf("faltan los datos de combate de la partida")
			}
			targets, err := rules.Targets(&state, attacker.ID, combat.Definition.AttackRange)
			if err != nil {
				return nil, err
			}
			return json.Marshal(TargetsQueryResponse{QueryID: message.QueryID, Targets: targets})
		case "estimar_daño":
			attacker, err := queryUnit(&state, playerID, message.UnitID)
			if err != nil {
				return nil, err
			}
			if message.TargetID == nil {
				return nil, fmt.Errorf("falta idObjetivo")
			}
			target, exists := state.Units[*message.TargetID]
			if !exists || target.Owner == attacker.Owner || target.Health <= 0 {
				return nil, fmt.Errorf("el objetivo no es una unidad enemiga viva")
			}
			if combat == nil {
				return nil, fmt.Errorf("faltan los datos de combate de la partida")
			}
			withinRange, err := rules.InAttackRange(attacker.Position, target.Position, combat.Definition.AttackRange)
			if err != nil {
				return nil, err
			}
			if !withinRange {
				return nil, fmt.Errorf("el objetivo está fuera del rango de ataque")
			}
			attackerType, exists := combat.Units[attacker.Type]
			if !exists || attackerType.BaseDamage == nil {
				return nil, fmt.Errorf("daño base pendiente para la unidad atacante %q", attacker.Type)
			}
			advantage, err := combat.Advantages.Multiplier(attacker.Type, target.Type)
			if err != nil {
				return nil, err
			}
			if target.Position.Y < 0 || target.Position.Y >= len(state.Map) || target.Position.X < 0 || target.Position.X >= len(state.Map[target.Position.Y]) {
				return nil, fmt.Errorf("posición del objetivo fuera del mapa")
			}
			baseDamage := rules.CalculateBaseDamage(float64(*attackerType.BaseDamage), advantage, state.Map[target.Position.Y][target.Position.X].Terrain.DefenseBonus)
			bounds, err := rules.EstimateDamage(baseDamage, combat.Definition.RandomFactor)
			if err != nil {
				return nil, err
			}
			return json.Marshal(DamageEstimateQueryResponse{QueryID: message.QueryID, DamageMinimum: bounds.Minimum, DamageMaximum: bounds.Maximum})
		default:
			return nil, fmt.Errorf("consulta no admitida: %q", message.Query)
		}
	})
}

func queryUnit(state *model.GameState, playerID model.PlayerID, unitID *model.UnitID) (model.Unit, error) {
	if unitID == nil {
		return model.Unit{}, fmt.Errorf("falta idUnidad")
	}
	unit, exists := state.Units[*unitID]
	if !exists || unit.Owner != playerID {
		return model.Unit{}, fmt.Errorf("la unidad no pertenece al jugador")
	}
	return unit, nil
}

func (room *Room) cachedReachable(unitID model.UnitID) (map[model.Pos]int, error) {
	version := room.queryCache.currentVersion()
	state := room.Game().Snapshot()
	key := reachableCacheKey{unitID: unitID, turn: state.Turn}
	return room.queryCache.getOrCompute(version, key, func() (map[model.Pos]int, error) {
		return world.Reachable(state, unitID, world.Directions(state.Config.MovementDirections), nil)
	})
}
