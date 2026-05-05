package storage

import (
	"sync"
	"booking-service/internal/models"
)

type Store struct {
	mu       sync.RWMutex
	processes map[models.ProcessKey]*models.Process
}

func NewStore() *Store {
	return &Store{
		processes: make(map[models.ProcessKey]*models.Process),
	}
}

func (s *Store) Get(key models.ProcessKey) (*models.Process, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	p, ok := s.processes[key]
	return p, ok
}

func (s *Store) Set(p *models.Process) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.processes[p.ProcessKey] = p
}