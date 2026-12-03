package rest

import (
	"context"
	"sync"
)

// memState is an in-memory State for unit tests. The live state is in the instance database
// (internal/pgstore); its behaviour is proven there.
type memState struct {
	mu     sync.Mutex
	cursor string
	have   bool
	seen   map[string]string
}

func newMemState() *memState { return &memState{seen: map[string]string{}} }

func (m *memState) Cursor(context.Context) (string, bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.cursor, m.have, nil
}

func (m *memState) SetCursor(_ context.Context, c string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.cursor, m.have = c, true
	return nil
}

func (m *memState) AlreadyEmitted(_ context.Context, id, modified string) (bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	prev, ok := m.seen[id]
	return ok && prev == modified, nil
}

func (m *memState) MarkEmitted(_ context.Context, id, modified string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.seen[id] = modified
	return nil
}

// forgetCursor simulates losing the checkpoint row while the dedupe records survive.
func (m *memState) forgetCursor() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.cursor, m.have = "", false
}

// forgetAll simulates losing all of a source's state: the cursor and the dedupe records.
func (m *memState) forgetAll() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.cursor, m.have = "", false
	m.seen = map[string]string{}
}
