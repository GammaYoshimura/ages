// Package lobby provides the temporary in-memory lobby used by the web prototype.
package lobby

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"

	"edades/core/data"
	"edades/core/model"
	"edades/server/internal/match"
)

type Manager struct {
	mu        sync.RWMutex
	rooms     map[string]*demoRoom
	loop      *match.CommandLoop
	scheduler *match.Scheduler
	registry  *match.Registry
	ws        http.Handler
}

type demoRoom struct {
	room       *match.Room
	players    map[string]model.PlayerID
	joined     map[string]bool
	tokens     [2]string
	clock      *match.TurnClock
	clockArmed bool
}

type CreatedMatch struct {
	MatchID     string `json:"partidaId"`
	PlayerToken string `json:"tokenJugador"`
	InviteToken string `json:"tokenInvitacion"`
	PlayerID    int    `json:"jugador"`
}

func NewManager() (*Manager, error) {
	loop, err := match.NewCommandLoop(64)
	if err != nil {
		return nil, err
	}
	registry := match.NewRegistry()
	combat := demoCombatQueryData()
	if err := match.RegisterCoreCommandsWithCombat(registry, combat); err != nil {
		loop.Close()
		return nil, err
	}
	if err := match.RegisterCoreQueriesWithCombat(registry, combat); err != nil {
		loop.Close()
		return nil, err
	}
	scheduler := match.NewScheduler()
	manager := &Manager{rooms: make(map[string]*demoRoom), loop: loop, scheduler: scheduler, registry: registry}
	limits := match.ConnectionLimits{MaxMessageBytes: 64 * 1024, MaxMessagesPerSecond: 60, MaxQueriesPerSecond: 20}
	manager.ws, err = match.LobbyWebSocketHandler(manager.join, loop, registry, limits)
	if err != nil {
		loop.Close()
		scheduler.Close()
		return nil, err
	}
	return manager, nil
}

func demoCombatQueryData() *match.CombatQueryData {
	factorMinimum, factorMaximum := 0.9, 1.1
	rangeMinimum, rangeMaximum := 1, 2
	distanceMetric := data.DistanceManhattan
	attackerDamage, defenderDamage := 4, 3
	advantage, reverseAdvantage := 1.5, 1.0
	return &match.CombatQueryData{
		Definition: data.CombatDefinition{
			RandomFactor: data.FloatRange{Minimum: &factorMinimum, Maximum: &factorMaximum},
			AttackRange:  data.AttackRangeDefinition{Metric: &distanceMetric, Minimum: &rangeMinimum, Maximum: &rangeMaximum},
		},
		Advantages: data.NewAdvantageTable(map[string]map[string]*float64{
			"unidad-ficticia-a": {"unidad-ficticia-b": &advantage},
			"unidad-ficticia-b": {"unidad-ficticia-a": &reverseAdvantage},
		}),
		Units: map[string]data.UnitType{
			"unidad-ficticia-a": {ID: "unidad-ficticia-a", BaseDamage: &attackerDamage},
			"unidad-ficticia-b": {ID: "unidad-ficticia-b", BaseDamage: &defenderDamage},
		},
	}
}

func (manager *Manager) Close() {
	manager.scheduler.Close()
	manager.loop.Close()
}

func (manager *Manager) Register(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/partidas", manager.create)
	mux.HandleFunc("GET /api/partidas/{id}/estado", manager.state)
	mux.Handle("GET /ws", manager.ws)
}

func (manager *Manager) create(response http.ResponseWriter, _ *http.Request) {
	matchID, err := randomHex(8)
	if err != nil {
		http.Error(response, "no se pudo crear la partida", http.StatusInternalServerError)
		return
	}
	var tokens [2]string
	for index := range tokens {
		tokens[index], err = randomHex(24)
		if err != nil {
			http.Error(response, "no se pudo crear la partida", http.StatusInternalServerError)
			return
		}
	}
	state, err := demoState()
	if err != nil {
		http.Error(response, "no se pudo crear la partida", http.StatusInternalServerError)
		return
	}
	room, err := match.NewRoomWithID(matchID, state, 2)
	if err != nil {
		http.Error(response, "no se pudo crear la partida", http.StatusInternalServerError)
		return
	}
	clock, err := match.NewTurnClock(room, manager.loop, manager.scheduler)
	if err != nil {
		http.Error(response, "no se pudo crear la partida", http.StatusInternalServerError)
		return
	}
	players := map[string]model.PlayerID{tokens[0]: 1, tokens[1]: 2}
	for seat, token := range tokens {
		if err := room.RegisterTestToken(seat, model.PlayerID(seat+1), token); err != nil {
			http.Error(response, "no se pudo crear la partida", http.StatusInternalServerError)
			return
		}
	}
	manager.mu.Lock()
	manager.rooms[matchID] = &demoRoom{room: room, players: players, joined: make(map[string]bool), tokens: tokens, clock: clock}
	manager.mu.Unlock()
	writeJSON(response, http.StatusCreated, CreatedMatch{MatchID: matchID, PlayerToken: tokens[0], InviteToken: tokens[1], PlayerID: 1})
}

func (manager *Manager) state(response http.ResponseWriter, request *http.Request) {
	matchID, token := request.PathValue("id"), strings.TrimPrefix(request.Header.Get("Authorization"), "Bearer ")
	manager.mu.RLock()
	demo := manager.rooms[matchID]
	if demo == nil {
		manager.mu.RUnlock()
		http.Error(response, "partida o token no válido", http.StatusNotFound)
		return
	}
	playerID, valid := demo.players[token]
	ready := demo.joined[demo.tokens[0]] && demo.joined[demo.tokens[1]]
	manager.mu.RUnlock()
	if !valid {
		http.Error(response, "partida o token no válido", http.StatusNotFound)
		return
	}
	if !ready {
		writeJSON(response, http.StatusOK, map[string]bool{"listo": false})
		return
	}
	message, err := demo.room.CompleteStateMessage(playerID)
	if err != nil {
		http.Error(response, "no se pudo leer el estado", http.StatusInternalServerError)
		return
	}
	response.Header().Set("Content-Type", "application/json; charset=utf-8")
	_, _ = response.Write(message)
}

func (manager *Manager) join(matchID, token string) (*match.Room, model.PlayerID, error) {
	manager.mu.Lock()
	defer manager.mu.Unlock()
	demo := manager.rooms[matchID]
	if demo == nil {
		return nil, 0, fmt.Errorf("partida desconocida")
	}
	playerID, exists := demo.players[token]
	if !exists {
		return nil, 0, fmt.Errorf("token desconocido")
	}
	if !demo.joined[token] {
		if _, err := demo.room.Join(token); err != nil {
			return nil, 0, err
		}
		demo.joined[token] = true
	}
	if !demo.clockArmed && demo.joined[demo.tokens[0]] && demo.joined[demo.tokens[1]] {
		if err := demo.clock.Arm(); err != nil {
			return nil, 0, err
		}
		demo.clockArmed = true
	}
	return demo.room, playerID, nil
}

func demoState() (model.GameState, error) {
	state := model.NewState(23, model.Config{TurnLimitMS: 60_000, MovementDirections: model.FourMovementDirections, TurnCounterMode: model.TurnCounterPerRound})
	state.Map = [][]model.Tile{
		{{Terrain: demoTerrain("terreno-ficticio-a", 1, true, 0)}, {Terrain: demoTerrain("terreno-ficticio-b", 3, true, 0.25)}, {Terrain: demoTerrain("terreno-ficticio-a", 1, true, 0)}},
		{{Terrain: demoTerrain("terreno-ficticio-a", 1, true, 0)}, {Terrain: demoTerrain("terreno-ficticio-a", 1, true, 0)}, {Terrain: demoTerrain("terreno-ficticio-c", 0, false, 0)}},
	}
	if err := model.AddUnit(&state, model.Unit{ID: 1, Type: "unidad-ficticia-a", Owner: 1, Position: model.Pos{X: 0, Y: 0}, Health: 12, MaxHealth: 12, MovementPerTurn: 4, MovementLeft: 4, ActionsPerTurn: 1, ActionsLeft: 1, Inventory: map[string]int{}}); err != nil {
		return model.GameState{}, err
	}
	if err := model.AddUnit(&state, model.Unit{ID: 2, Type: "unidad-ficticia-b", Owner: 2, Position: model.Pos{X: 1, Y: 1}, Health: 8, MaxHealth: 8, MovementPerTurn: 3, MovementLeft: 3, ActionsPerTurn: 2, ActionsLeft: 2, Inventory: map[string]int{}}); err != nil {
		return model.GameState{}, err
	}
	if err := state.StartTurnAt(time.Now().UnixMilli()); err != nil {
		return model.GameState{}, err
	}
	return state, nil
}

func demoTerrain(id string, movement int, passable bool, defense float64) model.Terrain {
	return model.Terrain{Type: id, MovementCost: movement, Passable: passable, DefenseBonus: defense}
}

func randomHex(bytes int) (string, error) {
	value := make([]byte, bytes)
	if _, err := rand.Read(value); err != nil {
		return "", err
	}
	return hex.EncodeToString(value), nil
}

func writeJSON(response http.ResponseWriter, status int, value any) {
	response.Header().Set("Content-Type", "application/json; charset=utf-8")
	response.WriteHeader(status)
	_ = json.NewEncoder(response).Encode(value)
}
