package storage

import (
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/paulomarcusso/internal/domain"
)

type InMemoryStore struct {
	mu   sync.RWMutex
	jobs map[string]*domain.Job
}

func NewInMemoryStore() *InMemoryStore {
	return &InMemoryStore{
		jobs: make(map[string]*domain.Job),
	}
}

func (s *InMemoryStore) CreateJob(jobType domain.JobType, payload string) *domain.Job {

	s.mu.Lock()
	defer s.mu.Unlock()

	id := uuid.NewString()
	now := time.Now().UTC()

	job := &domain.Job{
		ID:        id,
		Type:      jobType,
		Payload:   payload,
		Status:    domain.JobStatusPending,
		Attempts:  0,
		CreatedAt: now,
		UpdatedAt: now,
	}

	s.jobs[id] = job
	println("job created with id:", id)
	return job
}

func (s *InMemoryStore) GetJob(id string) (*domain.Job, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	job, ok := s.jobs[id]
	return job, ok
}

func (s *InMemoryStore) UpdateJob(job *domain.Job) {
	s.mu.Lock()
	defer s.mu.Unlock()

	job.UpdatedAt = time.Now().UTC()
	s.jobs[job.ID] = job
}
