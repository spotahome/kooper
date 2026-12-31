package controller

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"k8s.io/client-go/util/workqueue"

	"github.com/spotahome/kooper/v2/log"
)

func TestRetryProcessorForgetsKeyAfterSuccess(t *testing.T) {
	const key = "ns/test"

	ctx := context.Background()
	rl := workqueue.NewTypedItemExponentialFailureRateLimiter[any](time.Millisecond, time.Millisecond)
	wq := workqueue.NewTypedRateLimitingQueue[any](rl)
	defer wq.ShutDown()
	queue := newRateLimitingBlockingQueue(2, wq)

	fail := true
	proc := newRetryProcessor("test", queue, log.Dummy, processorFunc(func(_ context.Context, _ string) error {
		if fail {
			return errors.New("transient error")
		}
		return nil
	}))

	// Fail once, the key is requeued and has one failure registered.
	require.NoError(t, proc.Process(ctx, key))
	assert.Equal(t, 1, wq.NumRequeues(key))

	// Processing succeeds, so the failure history of the key must be reset.
	fail = false
	require.NoError(t, proc.Process(ctx, key))
	assert.Equal(t, 0, wq.NumRequeues(key))

	// Later transient failures must have the full retry budget again.
	fail = true
	for i := 0; i < 2; i++ {
		require.NoError(t, proc.Process(ctx, key))
	}
	assert.Equal(t, 2, wq.NumRequeues(key))
}
