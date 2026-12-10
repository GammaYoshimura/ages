package match_test

import (
	"sync/atomic"
	"testing"
	"time"

	"edades/server/internal/match"
)

func TestPlanificador(t *testing.T) {
	scheduler := match.NewScheduler()
	defer scheduler.Close()
	const timerCount = 1000
	var completed atomic.Int64
	var concurrent atomic.Int64
	var maximumConcurrent atomic.Int64
	done := make(chan struct{}, timerCount)
	deadline := time.Now().Add(20 * time.Millisecond)
	for range timerCount {
		if _, err := scheduler.Schedule(deadline, func() {
			current := concurrent.Add(1)
			for previous := maximumConcurrent.Load(); current > previous && !maximumConcurrent.CompareAndSwap(previous, current); previous = maximumConcurrent.Load() {
			}
			completed.Add(1)
			concurrent.Add(-1)
			done <- struct{}{}
		}); err != nil {
			t.Fatal(err)
		}
	}
	deadlineWait := time.After(5 * time.Second)
	for range timerCount {
		select {
		case <-done:
		case <-deadlineWait:
			t.Fatalf("solo se ejecutaron %d de %d vencimientos", completed.Load(), timerCount)
		}
	}
	if completed.Load() != timerCount || maximumConcurrent.Load() != 1 {
		t.Fatalf("callbacks ejecutados=%d, máximo concurrente=%d", completed.Load(), maximumConcurrent.Load())
	}
	if _, err := scheduler.Schedule(time.Now(), func() {}); err != nil {
		t.Fatalf("el planificador no aceptó un vencimiento inmediato: %v", err)
	}
}
