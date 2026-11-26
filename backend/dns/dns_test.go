package dns

import (
	"context"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLookupAddrContext_ConcurrentAndCached(t *testing.T) {
	var calls atomic.Int32
	svc := &DnsQueryService{
		queryTimeout: 2 * time.Second,
		lookupHostFn: func(ctx context.Context, ip string) ([]string, error) {
			calls.Add(1)
			time.Sleep(40 * time.Millisecond)
			if ip == "192.168.1.2" {
				return []string{"nas.lan."}, nil
			}
			return nil, context.DeadlineExceeded
		},
	}

	start := time.Now()
	res, err := svc.LookupAddrContext(context.Background(), []string{
		"192.168.1.2",
		"1.1.1.1",
		"8.8.8.8",
		"192.168.1.2",
	})
	elapsed := time.Since(start)

	require.NoError(t, err)
	assert.Equal(t, []string{"nas.lan"}, res["192.168.1.2"])
	assert.NotContains(t, res, "1.1.1.1")
	assert.Equal(t, int32(3), calls.Load())
	// 并发执行应显著快于 3*40ms 串行耗时
	assert.Less(t, elapsed, 100*time.Millisecond)

	// 二次请求命中正/负缓存，不再触发底层查询
	res2, err := svc.LookupAddrContext(context.Background(), []string{"192.168.1.2", "1.1.1.1"})
	require.NoError(t, err)
	assert.Equal(t, []string{"nas.lan"}, res2["192.168.1.2"])
	assert.Equal(t, int32(3), calls.Load())
}
