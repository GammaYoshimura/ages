package match

import (
	"context"
	"fmt"
	"sync"
	"time"
)

type TurnClock struct {
	room      *Room
	loop      *CommandLoop
	scheduler *Scheduler
	mu        sync.Mutex
	timerID   TimerID
}

func NewTurnClock(room *Room, loop *CommandLoop, scheduler *Scheduler) (*TurnClock, error) {
	if room == nil || loop == nil || scheduler == nil {
		return nil, fmt.Errorf("sala, cola y planificador son obligatorios")
	}
	clock := &TurnClock{room: room, loop: loop, scheduler: scheduler}
	room.SetTurnClock(clock)
	return clock, nil
}

func (clock *TurnClock) Arm() error {
	state := clock.room.Game().Snapshot()
	if state.TurnDeadlineUTC == nil {
		return fmt.Errorf("el turno no tiene límite UTC")
	}
	clock.mu.Lock()
	defer clock.mu.Unlock()
	if clock.timerID != 0 {
		clock.scheduler.Cancel(clock.timerID)
	}
	deadline := state.TurnDeadlineUTC.UTC()
	timerID, err := clock.scheduler.Schedule(deadline, func() {
		go clock.expire(deadline)
	})
	if err != nil {
		return err
	}
	clock.timerID = timerID
	return nil
}

func (clock *TurnClock) Stop() {
	clock.mu.Lock()
	if clock.timerID != 0 {
		clock.scheduler.Cancel(clock.timerID)
		clock.timerID = 0
	}
	clock.mu.Unlock()
}

func (clock *TurnClock) expire(deadline time.Time) {
	ctx := context.Background()
	nowMS := time.Now().UnixMilli()
	_, _ = clock.loop.Submit(ctx, func(context.Context) error {
		state := clock.room.Game().Snapshot()
		if state.TurnDeadlineUTC == nil || !state.TurnDeadlineUTC.Equal(deadline) {
			return nil
		}
		emitted, err := clock.room.tick(nowMS)
		if err != nil {
			return err
		}
		return clock.room.BroadcastEvents(ctx, emitted)
	})
}
