package main

import (
	"fmt"
	"sync"
	"sync/atomic"
	"time"

	"github.com/wyw14/cry-133/internal/abatement"
	"github.com/wyw14/cry-133/internal/model"
)

func main() {
	clock := model.FixedClock{Value: time.Now()}
	// Limit 100. Two chambers each request 60 concurrently -> only one may win.
	pool, err := abatement.NewPool(clock, 100)
	if err != nil {
		panic(err)
	}
	const chambers = 2
	const capacity = 60
	var wg sync.WaitGroup
	var successes int64
	var failures int64
	start := make(chan struct{})
	for i := 0; i < chambers; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			<-start
			chamberID := fmt.Sprintf("etch-%d", idx)
			op := model.NewIdentity("operation")
			lease, err := pool.Acquire(chamberID, op, capacity)
			if err == nil {
				atomic.AddInt64(&successes, 1)
				_ = lease
			} else {
				atomic.AddInt64(&failures, 1)
			}
		}(i)
	}
	close(start)
	wg.Wait()

	used, limit := pool.Usage()
	fmt.Printf("successes=%d failures=%d used=%d limit=%d leases=%d\n",
		successes, failures, used, limit, len(pool.Leases()))

	if successes != 1 {
		panic(fmt.Sprintf("expected exactly 1 granted lease, got %d", successes))
	}
	if used > limit {
		panic(fmt.Sprintf("abatement over capacity: used=%d limit=%d", used, limit))
	}
	if int(used) != capacity {
		panic(fmt.Sprintf("expected used=%d, got %d", capacity, used))
	}
	fmt.Println("OK: capacity bound, only one chamber granted")
}
