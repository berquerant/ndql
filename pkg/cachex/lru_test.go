package cachex_test

import (
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/berquerant/ndql/pkg/cachex"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewLRU(t *testing.T) {
	src := func(k string) (string, error) { return k, nil }

	tests := []struct {
		name    string
		size    int
		source  func(string) (string, error)
		wantErr error
	}{
		{
			name:    "nil source",
			size:    10,
			source:  nil,
			wantErr: cachex.ErrNoSource,
		},
		{
			name:    "size zero",
			size:    0,
			source:  src,
			wantErr: cachex.ErrInvalidSize,
		},
		{
			name:    "size negative",
			size:    -1,
			source:  src,
			wantErr: cachex.ErrInvalidSize,
		},
		{
			name:    "size large negative",
			size:    -100,
			source:  src,
			wantErr: cachex.ErrInvalidSize,
		},
		{
			name:   "size one",
			size:   1,
			source: src,
		},
		{
			name:   "size ten",
			size:   10,
			source: src,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			c, err := cachex.NewLRU(tc.size, tc.source)
			if tc.wantErr != nil {
				assert.Nil(t, c)
				assert.ErrorIs(t, err, tc.wantErr)
				return
			}
			require.NoError(t, err)
			require.NotNil(t, c)
		})
	}
}

type lruGetStep struct {
	key       string
	fail      bool
	wantVal   string
	wantErr   error
	wantCalls int
}

func TestLRUGet(t *testing.T) {
	errBoom := errors.New("boom")

	tests := []struct {
		name  string
		size  int
		steps []lruGetStep
	}{
		{
			name: "size one hit replace and reload",
			size: 1,
			steps: []lruGetStep{
				{key: "a", wantVal: "a#1", wantCalls: 1},
				{key: "a", wantVal: "a#1", wantCalls: 1},
				{key: "b", wantVal: "b#2", wantCalls: 2},
				{key: "b", wantVal: "b#2", wantCalls: 2},
				{key: "a", wantVal: "a#3", wantCalls: 3},
			},
		},
		{
			name: "evicts least recently used after hit promotes entry",
			size: 2,
			steps: []lruGetStep{
				{key: "a", wantVal: "a#1", wantCalls: 1},
				{key: "b", wantVal: "b#2", wantCalls: 2},
				{key: "a", wantVal: "a#1", wantCalls: 2}, // promotes "a"; "b" is LRU
				{key: "c", wantVal: "c#3", wantCalls: 3}, // evicts "b"
				{key: "a", wantVal: "a#1", wantCalls: 3},
				{key: "b", wantVal: "b#4", wantCalls: 4}, // reloads "b", evicts "c"
				{key: "c", wantVal: "c#5", wantCalls: 5},
			},
		},
		{
			name: "does not cache errors and retries load",
			size: 2,
			steps: []lruGetStep{
				{key: "x", fail: true, wantErr: errBoom, wantCalls: 1},
				{key: "x", wantVal: "x#2", wantCalls: 2},
				{key: "x", wantVal: "x#2", wantCalls: 2},
			},
		},
		{
			name: "error does not evict existing entries",
			size: 2,
			steps: []lruGetStep{
				{key: "a", wantVal: "a#1", wantCalls: 1},
				{key: "b", wantVal: "b#2", wantCalls: 2},
				{key: "c", fail: true, wantErr: errBoom, wantCalls: 3},
				{key: "a", wantVal: "a#1", wantCalls: 3},
				{key: "b", wantVal: "b#2", wantCalls: 3},
			},
		},
		{
			name: "size three eviction order",
			size: 3,
			steps: []lruGetStep{
				{key: "a", wantVal: "a#1", wantCalls: 1},
				{key: "b", wantVal: "b#2", wantCalls: 2},
				{key: "c", wantVal: "c#3", wantCalls: 3},
				{key: "a", wantVal: "a#1", wantCalls: 3},
				{key: "d", wantVal: "d#4", wantCalls: 4}, // evicts "b"
				{key: "c", wantVal: "c#3", wantCalls: 4},
				{key: "a", wantVal: "a#1", wantCalls: 4},
				{key: "b", wantVal: "b#5", wantCalls: 5}, // evicts "d"
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var calls int
			var curFail bool
			c, err := cachex.NewLRU(tc.size, func(k string) (string, error) {
				calls++
				if curFail {
					return "", errBoom
				}
				return fmt.Sprintf("%s#%d", k, calls), nil
			})
			require.NoError(t, err)
			for i, s := range tc.steps {
				curFail = s.fail
				got, err := c.Get(s.key)
				if s.wantErr != nil {
					assert.ErrorIs(t, err, s.wantErr, "step %d (key=%q)", i, s.key)
				} else {
					require.NoError(t, err, "step %d (key=%q)", i, s.key)
					assert.Equal(t, s.wantVal, got, "step %d (key=%q)", i, s.key)
				}
				assert.Equal(t, s.wantCalls, calls, "step %d (key=%q)", i, s.key)
			}
		})
	}
}

func TestLRUConcurrentAccess(t *testing.T) {
	errBoom := errors.New("boom")

	tests := []struct {
		name       string
		size       int
		goroutines int
		iters      int
		keySpace   int
		failEvery  int64
	}{
		{
			name:       "size one contention",
			size:       1,
			goroutines: 8,
			iters:      100,
			keySpace:   4,
		},
		{
			name:       "size sixteen contention",
			size:       16,
			goroutines: 16,
			iters:      200,
			keySpace:   24,
		},
		{
			name:       "contention with transient errors",
			size:       8,
			goroutines: 12,
			iters:      150,
			keySpace:   16,
			failEvery:  5,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var calls atomic.Int64
			c, err := cachex.NewLRU(tc.size, func(k string) (string, error) {
				n := calls.Add(1)
				if tc.failEvery > 0 && n%tc.failEvery == 0 {
					return "", errBoom
				}
				return "val:" + k, nil
			})
			require.NoError(t, err)

			var wg sync.WaitGroup
			for g := range tc.goroutines {
				wg.Add(1)
				go func(id int) {
					defer wg.Done()
					for i := range tc.iters {
						key := fmt.Sprintf("k-%d", (id+i)%tc.keySpace)
						v, err := c.Get(key)
						if err != nil {
							assert.ErrorIs(t, err, errBoom)
							continue
						}
						assert.Equal(t, "val:"+key, v)
					}
				}(g)
			}
			wg.Wait()

			assert.Greater(t, calls.Load(), int64(0))
		})
	}
}
