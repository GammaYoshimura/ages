package match_test

import (
	"context"
	"reflect"
	"sort"
	"sync"
	"testing"

	"edades/server/internal/match"
)

func TestSerie(t *testing.T) {
	loop, err := match.NewCommandLoop(100)
	if err != nil {
		t.Fatal(err)
	}
	defer loop.Close()

	type submitted struct {
		ticket uint64
		id     int
	}
	var observed []int
	var wait sync.WaitGroup
	results := make(chan submitted, 100)
	for id := range 100 {
		wait.Add(1)
		go func() {
			defer wait.Done()
			ticket, err := loop.Submit(context.Background(), func(context.Context) error {
				observed = append(observed, id)
				return nil
			})
			if err != nil {
				t.Errorf("Submit(%d): %v", id, err)
				return
			}
			results <- submitted{ticket: ticket, id: id}
		}()
	}
	wait.Wait()
	close(results)
	ordered := make([]submitted, 0, 100)
	for result := range results {
		ordered = append(ordered, result)
	}
	sort.Slice(ordered, func(i, j int) bool { return ordered[i].ticket < ordered[j].ticket })
	want := make([]int, len(ordered))
	for index, result := range ordered {
		want[index] = result.id
	}
	if !reflect.DeepEqual(observed, want) {
		t.Fatalf("orden aplicado = %v; orden de cola = %v", observed, want)
	}
}
