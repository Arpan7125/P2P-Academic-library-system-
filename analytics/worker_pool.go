package analytics

import (
	"log"
	"sync"
)

// ============================================================================
// GO CONCEPT: CONCURRENCY (Worker Pool, Channels, WaitGroups)
// ============================================================================

// Job represents a single task to be executed by a worker
type Job struct {
	ID      string
	Payload interface{}
	Action  func(payload interface{}) error
}

// WorkerPool manages a pool of goroutines that process background jobs
type WorkerPool struct {
	numWorkers int
	jobQueue   chan Job
	wg         sync.WaitGroup
	quit       chan bool
}

// NewWorkerPool initializes a pool with the specified number of workers.
// The queueSize determines the maximum number of pending jobs.
func NewWorkerPool(numWorkers, queueSize int) *WorkerPool {
	return &WorkerPool{
		numWorkers: numWorkers,
		jobQueue:   make(chan Job, queueSize),
		quit:       make(chan bool),
	}
}

// Start boots up the worker goroutines
func (p *WorkerPool) Start() {
	for i := 1; i <= p.numWorkers; i++ {
		p.wg.Add(1)
		go p.worker(i)
	}
	log.Printf("🧵 Started Worker Pool with %d workers", p.numWorkers)
}

// worker is the function run by each goroutine in the pool
func (p *WorkerPool) worker(id int) {
	defer p.wg.Done()
	
	// Range over the channel to read incoming jobs
	for {
		select {
		case job, ok := <-p.jobQueue:
			if !ok {
				// Channel closed, terminate worker
				return
			}
			
			// Execute the job
			err := job.Action(job.Payload)
			if err != nil {
				log.Printf("❌ Worker %d failed job %s: %v", id, job.ID, err)
			} else {
				// Success
			}
			
		case <-p.quit:
			// Terminate signal received
			log.Printf("🛑 Worker %d shutting down", id)
			return
		}
	}
}

// Submit non-blockingly queues a job if the queue isn't full.
// Returns false if the queue is utterly full (to prevent application backpressure).
func (p *WorkerPool) Submit(job Job) bool {
	select {
	case p.jobQueue <- job:
		return true
	default:
		log.Printf("⚠️ Worker Pool Queue Full: Dropped job %s", job.ID)
		return false
	}
}

// Stop gracefully shuts down the worker pool, waiting for current jobs to finish.
func (p *WorkerPool) Stop() {
	close(p.quit) // Broadcast stop signal to running workers
	close(p.jobQueue)
	p.wg.Wait()
	log.Println("🛑 Worker Pool shutdown complete.")
}
