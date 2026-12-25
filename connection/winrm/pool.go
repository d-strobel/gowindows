package winrm

import "sync"

// pool hands out the state of authentication methods which are bound to a TCP connection,
// so every concurrent request needs its own.
type pool[T any] struct {
	mu   sync.Mutex
	idle []T // grows up to the peak number of concurrent requests
}

// get returns an idle item or creates a new one.
func (p *pool[T]) get(create func() (T, error)) (T, error) {
	p.mu.Lock()
	defer p.mu.Unlock()

	if n := len(p.idle); n > 0 {
		item := p.idle[n-1]
		p.idle = p.idle[:n-1]
		return item, nil
	}

	return create()
}

// put makes an item available for the next request.
func (p *pool[T]) put(item T) {
	p.mu.Lock()
	defer p.mu.Unlock()

	p.idle = append(p.idle, item)
}

// drain removes and returns all idle items.
func (p *pool[T]) drain() []T {
	p.mu.Lock()
	defer p.mu.Unlock()

	idle := p.idle
	p.idle = nil
	return idle
}
