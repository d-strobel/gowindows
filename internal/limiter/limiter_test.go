package limiter

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/suite"
)

// Unit test suite for the limiter
type LimiterUnitTestSuite struct {
	suite.Suite
}

func TestLimiterUnitTestSuite(t *testing.T) {
	suite.Run(t, &LimiterUnitTestSuite{})
}

func (suite *LimiterUnitTestSuite) TestUnlimited() {
	l := New(0)
	for range 100 {
		suite.Require().NoError(l.Acquire(context.Background()))
	}
	l.Release()
}

func (suite *LimiterUnitTestSuite) TestLimit() {
	l := New(2)
	suite.Require().NoError(l.Acquire(context.Background()))
	suite.Require().NoError(l.Acquire(context.Background()))

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Millisecond)
	defer cancel()
	suite.ErrorIs(l.Acquire(ctx), context.DeadlineExceeded)

	l.Release()
	suite.NoError(l.Acquire(context.Background()))
}

func (suite *LimiterUnitTestSuite) TestAcquireCanceledContextWithFreeSlot() {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	l := New(1)
	for range 100 {
		suite.Require().ErrorIs(l.Acquire(ctx), context.Canceled)
	}
}
