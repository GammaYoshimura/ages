package match

import (
	"context"
	"fmt"
	"sync"
)

type CommandTask func(context.Context) error

type commandRequest struct {
	ticket uint64
	task   CommandTask
	done   chan error
}

type CommandLoop struct {
	queue    chan commandRequest
	finished chan struct{}
	mu       sync.Mutex
	closed   bool
	next     uint64
}

func NewCommandLoop(queueCapacity int) (*CommandLoop, error) {
	if queueCapacity < 0 {
		return nil, fmt.Errorf("capacidad de cola negativa: %d", queueCapacity)
	}
	loop := &CommandLoop{
		queue:    make(chan commandRequest, queueCapacity),
		finished: make(chan struct{}),
	}
	go loop.run()
	return loop, nil
}

func (loop *CommandLoop) Submit(ctx context.Context, task CommandTask) (uint64, error) {
	if task == nil {
		return 0, fmt.Errorf("la tarea del comando no puede ser nil")
	}
	request := commandRequest{task: task, done: make(chan error, 1)}
	loop.mu.Lock()
	if loop.closed {
		loop.mu.Unlock()
		return 0, fmt.Errorf("la cola de comandos está cerrada")
	}
	loop.next++
	request.ticket = loop.next
	ticket := request.ticket
	select {
	case loop.queue <- request:
		loop.mu.Unlock()
	case <-ctx.Done():
		loop.mu.Unlock()
		return 0, ctx.Err()
	}
	select {
	case err := <-request.done:
		return ticket, err
	case <-ctx.Done():
		return ticket, ctx.Err()
	}
}

func (loop *CommandLoop) Close() {
	loop.mu.Lock()
	if !loop.closed {
		loop.closed = true
		close(loop.queue)
	}
	loop.mu.Unlock()
	<-loop.finished
}

func (loop *CommandLoop) run() {
	defer close(loop.finished)
	for request := range loop.queue {
		request.done <- request.task(context.Background())
		close(request.done)
	}
}
