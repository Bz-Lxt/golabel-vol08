// Package history keeps an append-only record of attempt errors.
package history

import "sync"

// History records one entry per failed attempt. It is safe for concurrent
// use, and its zero value is ready to use.
type History struct {
	mu   sync.Mutex
	errs []error
}

// Add appends err to the history. Nil errors are ignored.
func (h *History) Add(err error) {
	if err == nil {
		return
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	h.errs = append(h.errs, err)
}

// Errors returns an independent copy of the recorded errors, oldest first.
// Mutating the returned slice never affects the history itself.
func (h *History) Errors() []error {
	h.mu.Lock()
	defer h.mu.Unlock()
	out := make([]error, len(h.errs))
	copy(out, h.errs)
	return out
}

// Len reports how many errors have been recorded.
func (h *History) Len() int {
	h.mu.Lock()
	defer h.mu.Unlock()
	return len(h.errs)
}

// Last returns the most recently recorded error, or nil when the history is
// empty.
func (h *History) Last() error {
	h.mu.Lock()
	defer h.mu.Unlock()
	if len(h.errs) == 0 {
		return nil
	}
	return h.errs[len(h.errs)-1]
}
