package limiter

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestUnlimited(t *testing.T) {
	l := New(0)
	for range 100 {
		require.NoError(t, l.Acquire(context.Background()))
	}
	l.Release()
}

func TestLimit(t *testing.T) {
	l := New(2)
	require.NoError(t, l.Acquire(context.Background()))
	require.NoError(t, l.Acquire(context.Background()))

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Millisecond)
	defer cancel()
	assert.ErrorIs(t, l.Acquire(ctx), context.DeadlineExceeded)

	l.Release()
	assert.NoError(t, l.Acquire(context.Background()))
}

func TestAcquireCanceledContextWithFreeSlot(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	l := New(1)
	for range 100 {
		require.ErrorIs(t, l.Acquire(ctx), context.Canceled)
	}
}
