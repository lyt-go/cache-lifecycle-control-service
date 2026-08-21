package store

import (
	"sync"
	"time"

	"cachesvc/internal/lifecycle/model"
)

type Store struct {
	mu        sync.Mutex
	writes    map[string]int
	states    map[string]model.VersionedState
	requests  map[string]model.Request
	events    map[string]int
	audits    map[string]string
	resources int
}

func New() *Store {
	return &Store{
		writes:   make(map[string]int),
		states:   make(map[string]model.VersionedState),
		requests: make(map[string]model.Request),
		events:   make(map[string]int),
		audits:   make(map[string]string),
	}
}

func (s *Store) Commit(key string)        { s.mu.Lock(); defer s.mu.Unlock(); s.writes[key]++ }
func (s *Store) Writes(key string) int    { s.mu.Lock(); defer s.mu.Unlock(); return s.writes[key] }
func (s *Store) Publish(key string)       { s.mu.Lock(); defer s.mu.Unlock(); s.events[key]++ }
func (s *Store) Events(key string) int    { s.mu.Lock(); defer s.mu.Unlock(); return s.events[key] }
func (s *Store) Audit(key, status string) { s.mu.Lock(); defer s.mu.Unlock(); s.audits[key] = status }
func (s *Store) AuditStatus(key string) string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.audits[key]
}

func (s *Store) SaveState(key string, next model.VersionedState) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	current := s.states[key]
	if !current.Accept(next) {
		return false
	}
	s.states[key] = next
	return true
}

func (s *Store) State(key string) model.VersionedState {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.states[key]
}

func (s *Store) SaveRequest(request model.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.requests[request.ID] = request.Snapshot()
}

func (s *Store) Request(key string) (model.Request, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	request, ok := s.requests[key]
	copyRequest := request.Snapshot()
	copyRequest.Deadline = time.Unix(1, 0)
	return copyRequest, ok
}

func (s *Store) Acquire() { s.mu.Lock(); defer s.mu.Unlock(); s.resources++ }
func (s *Store) Release() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.resources > 0 {
		s.resources--
	}
}
func (s *Store) OpenResources() int { s.mu.Lock(); defer s.mu.Unlock(); return s.resources }

func (s *Store) Rollback(key string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.writes, key)
	delete(s.events, key)
	s.audits[key] = "failed"
}
