package abatement

import (
	"sync"
	"testing"
	"time"

	"github.com/wyw14/cry-133/internal/chamber"
	"github.com/wyw14/cry-133/internal/model"
)

type concurrentIgniter struct {
	mu      sync.Mutex
	started []string
}

func (igniter *concurrentIgniter) Ignite(chamberID string, operationID model.Identity) error {
	igniter.mu.Lock()
	igniter.started = append(igniter.started, chamberID+operationID.String())
	igniter.mu.Unlock()
	return nil
}

func TestConcurrentChambersRespectAbatementCapacity(t *testing.T) {
	clock := model.FixedClock{Value: time.Date(2026, 8, 25, 8, 0, 0, 0, time.UTC)}
	registry, err := chamber.NewRegistry(clock, "etch-a", "etch-b")
	if err != nil {
		t.Fatal(err)
	}
	chambers, err := chamber.NewCoordinator(registry)
	if err != nil {
		t.Fatal(err)
	}
	first := model.NewProcess("etch-a", "oxide-main", 1, clock.Now())
	second := model.NewProcess("etch-b", "oxide-main", 1, clock.Now())
	if _, err = chambers.Assign(first); err != nil {
		t.Fatal(err)
	}
	if _, err = chambers.Assign(second); err != nil {
		t.Fatal(err)
	}
	pool, err := NewPool(clock, 100)
	if err != nil {
		t.Fatal(err)
	}
	coordinator, err := NewCoordinator(pool, chambers)
	if err != nil {
		t.Fatal(err)
	}
	gate, err := NewPlasmaGate(coordinator, &concurrentIgniter{})
	if err != nil {
		t.Fatal(err)
	}
	results := make([]struct {
		Lease Lease
		Err   error
	}, 2)
	start := make(chan struct{})
	var workers sync.WaitGroup
	requests := []struct {
		chamberID  string
		operationID model.Identity
	}{{first.ChamberID, first.OperationID}, {second.ChamberID, second.OperationID}}
	for index, request := range requests {
		workers.Add(1)
		go func(index int, request struct {
			chamberID  string
			operationID model.Identity
		}) {
			defer workers.Done()
			<-start
			results[index].Lease, results[index].Err = gate.Start(request.chamberID, request.operationID, 70)
		}(index, request)
	}
	close(start)
	workers.Wait()
	succeeded := 0
	for _, result := range results {
		if result.Err == nil {
			succeeded++
		}
	}
	used, limit := coordinator.Usage()
	if succeeded != 1 || used > limit {
		t.Fatalf("abatement overbooked: successes=%d used=%d limit=%d results=%+v", succeeded, used, limit, results)
	}
}
