package winrm

import "sync"

// pool hands out the state of authentication methods which are bound to a TCP connection,
// so every concurrent request needs its own.
type pool[T any] struct {
	mu     sync.Mutex
	idle   []T // grows up to the peak number of concurrent requests
	closed bool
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
// It returns false if the pool is drained, the caller has to release the item then.
func (p *pool[T]) put(item T) bool {
	p.mu.Lock()
	defer p.mu.Unlock()

	if p.closed {
		return false
	}
	p.idle = append(p.idle, item)
	return true
}

// drain closes the pool, it removes and returns all idle items.
func (p *pool[T]) drain() []T {
	p.mu.Lock()
	defer p.mu.Unlock()

	idle := p.idle
	p.idle = nil
	p.closed = true
	return idle
}
