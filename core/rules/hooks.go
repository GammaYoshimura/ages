package rules

import (
	"fmt"

	"edades/core/model"
)

type StartTurnStage uint8

const (
	StageProduction StartTurnStage = iota + 1
	StageConstruction
	StageOrders
)

type StartTurnHook struct {
	Stage StartTurnStage
	Run   func(*model.GameState) error
}

var startTurnStageOrder = [...]StartTurnStage{StageProduction, StageConstruction, StageOrders}

// RunStartTurnHooks ejecuta los ganchos en orden de etapa y conserva el orden de registro dentro de cada etapa.
func RunStartTurnHooks(state *model.GameState, hooks []StartTurnHook) error {
	for _, hook := range hooks {
		if hook.Stage < StageProduction || hook.Stage > StageOrders {
			return fmt.Errorf("etapa de inicio de turno no válida: %d", hook.Stage)
		}
		if hook.Run == nil {
			return fmt.Errorf("gancho sin función para la etapa %d", hook.Stage)
		}
	}
	for _, stage := range startTurnStageOrder {
		for _, hook := range hooks {
			if hook.Stage == stage {
				if err := hook.Run(state); err != nil {
					return fmt.Errorf("gancho de etapa %d: %w", stage, err)
				}
			}
		}
	}
	return nil
}
