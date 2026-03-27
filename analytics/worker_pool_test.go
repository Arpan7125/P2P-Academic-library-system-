package analytics

import (
	"errors"
	"sync"
	"testing"
	"time"
)

func TestWorkerPool(t *testing.T) {
	pool := NewWorkerPool(3, 10)
	pool.Start()

	var counter int
	var mu sync.Mutex
	
	// Create an action that increments a counter
	incrementAction := func(payload interface{}) error {
		val := payload.(int)
		time.Sleep(10 * time.Millisecond) // simulate work
		
		mu.Lock()
		counter += val
		mu.Unlock()
		return nil
	}
	
	// Submit 5 jobs
	for i := 0; i < 5; i++ {
		success := pool.Submit(Job{
			ID:      "test-job",
			Payload: 1,
			Action:  incrementAction,
		})
		if !success {
			t.Errorf("Job submission failed unexpectedly")
		}
	}
	
	// Wait enough time for all to process
	time.Sleep(100 * time.Millisecond)
	
	mu.Lock()
	if counter != 5 {
		t.Errorf("Expected counter to be 5, got %d", counter)
	}
	mu.Unlock()
	
	pool.Stop()
}

func TestWorkerPoolErrorHandling(t *testing.T) {
	pool := NewWorkerPool(1, 1)
	pool.Start()

	// This action just returns an error
	errAction := func(payload interface{}) error {
		return errors.New("simulated task failure")
	}

	pool.Submit(Job{ID: "err-job", Payload: nil, Action: errAction})
	
	// Graceful shutdown after queueing
	time.Sleep(20 * time.Millisecond)
	pool.Stop()
	
	// Test passes if no panic occurred during the worker failure logging
}

func TestWorkerPoolFullQueue(t *testing.T) {
	// Pool with queue size 1, 0 workers (so queue doesn't drain)
	pool := NewWorkerPool(0, 1)
	
	// Submit first job (should fill queue)
	success1 := pool.Submit(Job{ID: "j1", Action: func(p interface{}) error { return nil }})
	if !success1 {
		t.Errorf("Expected first job to fit in queue")
	}
	
	// Submit second job (should drop)
	success2 := pool.Submit(Job{ID: "j2", Action: func(p interface{}) error { return nil }})
	if success2 {
		t.Errorf("Expected second job to fail submission because queue is full")
	}
}
