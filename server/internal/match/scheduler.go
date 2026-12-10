package match

import (
	"container/heap"
	"fmt"
	"sync"
	"time"
)

type TimerID uint64

type scheduledTask struct {
	id       TimerID
	deadline time.Time
	callback func()
	index    int
}

type taskHeap []*scheduledTask

func (tasks taskHeap) Len() int { return len(tasks) }
func (tasks taskHeap) Less(left, right int) bool {
	if tasks[left].deadline.Equal(tasks[right].deadline) {
		return tasks[left].id < tasks[right].id
	}
	return tasks[left].deadline.Before(tasks[right].deadline)
}
func (tasks taskHeap) Swap(left, right int) {
	tasks[left], tasks[right] = tasks[right], tasks[left]
	tasks[left].index = left
	tasks[right].index = right
}
func (tasks *taskHeap) Push(value any) {
	task := value.(*scheduledTask)
	task.index = len(*tasks)
	*tasks = append(*tasks, task)
}
func (tasks *taskHeap) Pop() any {
	old := *tasks
	last := len(old) - 1
	task := old[last]
	old[last] = nil
	task.index = -1
	*tasks = old[:last]
	return task
}

type schedulerRequest struct {
	task     *scheduledTask
	cancelID TimerID
	result   chan bool
}

// Scheduler manages all deadlines with one timer and one worker goroutine.
type Scheduler struct {
	requests chan schedulerRequest
	done     chan struct{}
	mu       sync.Mutex
	closed   bool
	nextID   TimerID
}

func NewScheduler() *Scheduler {
	scheduler := &Scheduler{requests: make(chan schedulerRequest), done: make(chan struct{})}
	go scheduler.run()
	return scheduler
}

func (scheduler *Scheduler) Schedule(deadline time.Time, callback func()) (TimerID, error) {
	if callback == nil {
		return 0, fmt.Errorf("el callback del planificador no puede ser nil")
	}
	scheduler.mu.Lock()
	if scheduler.closed {
		scheduler.mu.Unlock()
		return 0, fmt.Errorf("el planificador está cerrado")
	}
	scheduler.nextID++
	task := &scheduledTask{id: scheduler.nextID, deadline: deadline, callback: callback}
	request := schedulerRequest{task: task, result: make(chan bool, 1)}
	select {
	case scheduler.requests <- request:
		scheduler.mu.Unlock()
	case <-scheduler.done:
		scheduler.mu.Unlock()
		return 0, fmt.Errorf("el planificador está cerrado")
	}
	if !<-request.result {
		return 0, fmt.Errorf("no se pudo programar el vencimiento")
	}
	return task.id, nil
}

func (scheduler *Scheduler) Cancel(id TimerID) bool {
	scheduler.mu.Lock()
	if scheduler.closed {
		scheduler.mu.Unlock()
		return false
	}
	request := schedulerRequest{cancelID: id, result: make(chan bool, 1)}
	select {
	case scheduler.requests <- request:
		scheduler.mu.Unlock()
	case <-scheduler.done:
		scheduler.mu.Unlock()
		return false
	}
	return <-request.result
}

func (scheduler *Scheduler) Close() {
	scheduler.mu.Lock()
	if !scheduler.closed {
		scheduler.closed = true
		close(scheduler.requests)
	}
	scheduler.mu.Unlock()
	<-scheduler.done
}

func (scheduler *Scheduler) run() {
	defer close(scheduler.done)
	tasks := taskHeap{}
	heap.Init(&tasks)
	byID := make(map[TimerID]*scheduledTask)
	timer := time.NewTimer(time.Hour)
	if !timer.Stop() {
		<-timer.C
	}
	defer timer.Stop()
	for {
		if tasks.Len() == 0 {
			request, ok := <-scheduler.requests
			if !ok {
				return
			}
			scheduler.handleRequest(request, &tasks, byID)
			continue
		}
		delay := time.Until(tasks[0].deadline)
		if delay <= 0 {
			task := heap.Pop(&tasks).(*scheduledTask)
			delete(byID, task.id)
			task.callback()
			continue
		}
		timer.Reset(delay)
		select {
		case request, ok := <-scheduler.requests:
			stopAndDrain(timer)
			if !ok {
				return
			}
			scheduler.handleRequest(request, &tasks, byID)
		case <-timer.C:
		}
	}
}

func (scheduler *Scheduler) handleRequest(request schedulerRequest, tasks *taskHeap, byID map[TimerID]*scheduledTask) {
	if request.task != nil {
		heap.Push(tasks, request.task)
		byID[request.task.id] = request.task
		request.result <- true
		return
	}
	task, exists := byID[request.cancelID]
	if exists {
		heap.Remove(tasks, task.index)
		delete(byID, request.cancelID)
	}
	request.result <- exists
}

func stopAndDrain(timer *time.Timer) {
	if !timer.Stop() {
		select {
		case <-timer.C:
		default:
		}
	}
}
