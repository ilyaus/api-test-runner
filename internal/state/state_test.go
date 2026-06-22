package state

import (
	"fmt"
	"sync"
	"testing"
)

func TestSetGet(t *testing.T) {
	s := New()
	if _, ok := s.Get("missing"); ok {
		t.Fatalf("expected missing key to be absent")
	}
	s.Set(RuntimeValue{Name: "CREATED_NOTE_ID_1", Value: "abc", ProducedBy: "POST-notes.md#1"})
	got, ok := s.Get("CREATED_NOTE_ID_1")
	if !ok {
		t.Fatalf("expected key present")
	}
	if got.Value != "abc" || got.ProducedBy != "POST-notes.md#1" {
		t.Fatalf("unexpected value: %+v", got)
	}
	if !s.Has("CREATED_NOTE_ID_1") {
		t.Fatalf("Has should report true")
	}
}

func TestConcurrentAccess(t *testing.T) {
	s := New()
	var wg sync.WaitGroup
	const n = 100
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			name := fmt.Sprintf("VAR_%d", i)
			s.Set(RuntimeValue{Name: name, Value: fmt.Sprintf("v%d", i)})
			_, _ = s.Get(name)
			_ = s.Has(name)
		}(i)
	}
	wg.Wait()
	for i := 0; i < n; i++ {
		name := fmt.Sprintf("VAR_%d", i)
		if v, ok := s.Get(name); !ok || v.Value != fmt.Sprintf("v%d", i) {
			t.Fatalf("missing or wrong value for %s: %+v ok=%v", name, v, ok)
		}
	}
}
