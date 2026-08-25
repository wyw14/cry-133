package abatement

import (
	"sync"
	"testing"
	"time"

	"github.com/wyw14/cry-133/internal/model"
)

func TestRetiredLotCannotReleaseReassignedAbatementCapacity(t *testing.T) {
	clock := model.FixedClock{Value: time.Date(2026, 8, 25, 8, 0, 0, 0, time.UTC)}
	pool, err := NewPool(clock, 100)
	if err != nil {
		t.Fatal(err)
	}
	retired, err := pool.Acquire("etch-a", model.NewIdentity("operation"), 70)
	if err != nil {
		t.Fatal(err)
	}
	if err = pool.Release(retired); err != nil {
		t.Fatal(err)
	}
	current, err := pool.Acquire("etch-a", model.NewIdentity("operation"), 70)
	if err != nil {
		t.Fatal(err)
	}
	start := make(chan struct{})
	var workers sync.WaitGroup
	workers.Add(2)
	go func() {
		defer workers.Done()
		<-start
		_ = pool.Release(retired)
	}()
	go func() {
		defer workers.Done()
		<-start
		_, _ = pool.Current("etch-a")
	}()
	close(start)
	workers.Wait()
	lease, ok := pool.Current("etch-a")
	if !ok || lease.ID != current.ID || lease.Fence != current.Fence {
		t.Fatalf("retired cleanup released reassigned capacity: current=%+v found=%+v ok=%v", current, lease, ok)
	}
	used, _ := pool.Usage()
	if used != current.Capacity {
		t.Fatalf("abatement usage changed after retired cleanup: %d", used)
	}
}
