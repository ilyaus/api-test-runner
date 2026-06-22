// Package state provides a thread-safe store of captured runtime values for a
// single run. Concurrent access is guarded by an RWMutex per the constitution's
// thread-safety requirement.
package state

import "sync"

// RuntimeValue is a captured output produced by one scenario and consumed by
// dependent scenarios.
type RuntimeValue struct {
	Name       string
	Value      string
	ProducedBy string
}

// RuntimeState is a thread-safe map of variable name to captured value.
type RuntimeState struct {
	mu     sync.RWMutex
	values map[string]RuntimeValue
}

// New returns an initialized RuntimeState.
func New() *RuntimeState {
	return &RuntimeState{values: make(map[string]RuntimeValue)}
}

// Set stores a runtime value under its name.
func (s *RuntimeState) Set(v RuntimeValue) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.values[v.Name] = v
}

// Get returns the runtime value for name and whether it was present.
func (s *RuntimeState) Get(name string) (RuntimeValue, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	v, ok := s.values[name]
	return v, ok
}

// Has reports whether a value with the given name has been captured.
func (s *RuntimeState) Has(name string) bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	_, ok := s.values[name]
	return ok
}
