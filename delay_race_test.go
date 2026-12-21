package delay

import (
	"math/rand"
	"sync"
	"testing"
	"time"
)

func TestVariableWaitConcurrentRaceAndSetUnblocked(t *testing.T) {
	d := VariableUniform(time.Millisecond, 5*time.Millisecond, rand.New(rand.NewSource(42)))

	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 5; j++ {
				d.Wait()
			}
		}()
	}
	wg.Wait()

	// Ensure Set does not block behind a sleeping Wait.
	longDelay := Fixed(200 * time.Millisecond)
	started := make(chan struct{})
	done := make(chan struct{})
	go func() {
		close(started)
		longDelay.Wait()
		close(done)
	}()
	<-started
	time.Sleep(15 * time.Millisecond)

	setStart := time.Now()
	longDelay.Set(time.Millisecond)
	if elapsed := time.Since(setStart); elapsed > 80*time.Millisecond {
		t.Fatalf("Set blocked behind sleeping Wait for %v", elapsed)
	}
	<-done
}
