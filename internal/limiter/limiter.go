// Package limiter limits the number of concurrently running commands.
package limiter

import "context"

// Limiter is a counting semaphore. A nil Limiter does not limit anything.
type Limiter chan struct{}

// New returns a Limiter with n slots. It returns nil, i.e. no limit, if n is zero.
func New(n int) Limiter {
	if n == 0 {
		return nil
	}
	return make(Limiter, n)
}

// Acquire blocks until a slot is free or ctx is done.
// Every successful Acquire must be followed by a Release.
func (l Limiter) Acquire(ctx context.Context) error {
	if l == nil {
		return nil
	}

	// select picks randomly if both cases are ready, so check ctx first.
	if err := ctx.Err(); err != nil {
		return err
	}

	select {
	case l <- struct{}{}:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// Release frees a slot.
func (l Limiter) Release() {
	if l != nil {
		<-l
	}
}
