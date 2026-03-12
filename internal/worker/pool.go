package worker

import (
	"context"
	"log"
	"math/rand"
	"time"

	"github.com/paulomarcusso/internal/domain"
	"github.com/paulomarcusso/internal/storage"
)

const (
	MaxAttempts      = 3
	BaseBackoffMs    = 1000 //1s
	MaxQueueCapacity = 100
)

type Pool struct {
	store       *storage.InMemoryStore
	jobQueue    chan *domain.Job
	workerCount int
}

func NewPool(store *storage.InMemoryStore, workerCount int) *Pool {
	return &Pool{
		store:       store,
		jobQueue:    make(chan *domain.Job, MaxQueueCapacity),
		workerCount: workerCount,
	}
}

func (p *Pool) Start(ctx context.Context) {
	for i := 0; i < p.workerCount; i++ {
		go p.worker(ctx, i)
	}
}

func (p *Pool) Enqueue(job *domain.Job) {
	log.Printf("enqueuing job %s", job.ID)
	p.jobQueue <- job
}

func (p *Pool) worker(ctx context.Context, id int) {

	for {
		select {
		case <-ctx.Done():
			log.Printf("worker %d shutting down", id)
			return
		case job := <-p.jobQueue:
			log.Printf("worker %d processing job %s", id, job.ID)
			ok := p.processJob(job, id)
			if !ok {
				p.handleRetry(ctx, job, id)
			}
		}
	}
}
func (p *Pool) processJob(job *domain.Job, workerID int) bool {
	job.Attempts++
	job.Status = domain.JobStatusRunning
	p.store.UpdateJob(job)

	log.Printf("worker %d processing job %s (attempt %d)", workerID, job.ID, job.Attempts)

	time.Sleep(time.Duration(rand.Intn(500)+200) * time.Millisecond)

	if rand.Float64() < 0.8 {
		job.Status = domain.JobStatusSuccess
		log.Printf("worker %d completed job %s", workerID, job.ID)
		p.store.UpdateJob(job)
		return true
	}

	job.Status = domain.JobStatusFailed
	log.Printf("worker %d failed job %s", workerID, job.ID)
	p.store.UpdateJob(job)
	log.Printf("worker %d finished job %s with status %s", workerID, job.ID, job.Status)
	return false
}

func (p *Pool) handleRetry(ctx context.Context, job *domain.Job, workerID int) {
	if job.Attempts >= MaxAttempts {
		log.Printf("worker %d: job %s reached max attempts (%d), not retrying",
			workerID, job.ID, job.Attempts)
		return
	}

	/**
	Tries (job.Attempts)			bits (1 << n)				Result (backoffMs)
	1ª try							1 << 0 (is 1)					100ms
	2ª try							1 << 1 (is 2)					200ms
	3ª try							1 << 2 (is 4)	                400ms
	4ª try							1 << 3 (is 8)					800ms
	*/
	backoffMs := BaseBackoffMs * (1 << (job.Attempts - 1))
	backoff := time.Duration(backoffMs) * time.Millisecond

	log.Printf("worker %d: scheduling retry for job %s in %v (attempt %d)",
		workerID, job.ID, backoff, job.Attempts+1)

	go func(j *domain.Job, delay time.Duration) {
		timer := time.NewTimer(delay)
		defer timer.Stop()

		select {
		case <-ctx.Done():
			log.Printf("retry for job %s canceled due to shutdown", j.ID)
			return
		case <-timer.C:
			log.Printf("re-enqueuing job %s for retry attempt %d", j.ID, j.Attempts+1)
			p.Enqueue(j)

		}
	}(job, backoff)
}
