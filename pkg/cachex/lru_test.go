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

func TestNewLRUValidation(t *testing.T) {
	src := func(k string) (string, error) { return k, nil }

	t.Run("nil source", func(t *testing.T) {
		c, err := cachex.NewLRU[string, string](10, nil)
		assert.Nil(t, c)
		assert.ErrorIs(t, err, cachex.ErrNoSource)
	})

	t.Run("non-positive size", func(t *testing.T) {
		for _, size := range []int{0, -1, -100} {
			c, err := cachex.NewLRU(size, src)
			assert.Nil(t, c)
			assert.ErrorIs(t, err, cachex.ErrInvalidSize)
		}
	})

	t.Run("size one allowed", func(t *testing.T) {
		c, err := cachex.NewLRU(1, src)
		require.NoError(t, err)
		require.NotNil(t, c)
		assert.Equal(t, 0, c.Len())
	})
}

func TestLRUHitMissAndEviction(t *testing.T) {
	var calls int
	c, err := cachex.NewLRU(2, func(k string) (string, error) {
		calls++
		return "v:" + k, nil
	})
	require.NoError(t, err)

	v, err := c.Get("a")
	require.NoError(t, err)
	assert.Equal(t, "v:a", v)
	assert.Equal(t, 1, calls)
	assert.Equal(t, 1, c.Len())

	v, err = c.Get("b")
	require.NoError(t, err)
	assert.Equal(t, "v:b", v)
	assert.Equal(t, 2, calls)
	assert.Equal(t, 2, c.Len())

	// Access "a" so "b" becomes least recently used.
	v, err = c.Get("a")
	require.NoError(t, err)
	assert.Equal(t, "v:a", v)
	assert.Equal(t, 2, calls)

	// Adding "c" evicts "b".
	v, err = c.Get("c")
	require.NoError(t, err)
	assert.Equal(t, "v:c", v)
	assert.Equal(t, 3, calls)
	assert.Equal(t, 2, c.Len())

	// "a" is still cached.
	_, err = c.Get("a")
	require.NoError(t, err)
	assert.Equal(t, 3, calls)

	// "b" was evicted and must be reloaded (evicting "c").
	_, err = c.Get("b")
	require.NoError(t, err)
	assert.Equal(t, 4, calls)
	assert.Equal(t, 2, c.Len())
}

func TestLRUSizeOne(t *testing.T) {
	var calls int
	c, err := cachex.NewLRU(1, func(k string) (int, error) {
		calls++
		return calls, nil
	})
	require.NoError(t, err)

	v, err := c.Get("a")
	require.NoError(t, err)
	assert.Equal(t, 1, v)

	v, err = c.Get("a")
	require.NoError(t, err)
	assert.Equal(t, 1, v)

	v, err = c.Get("b")
	require.NoError(t, err)
	assert.Equal(t, 2, v)
	assert.Equal(t, 1, c.Len())

	v, err = c.Get("a")
	require.NoError(t, err)
	assert.Equal(t, 3, v)
	assert.Equal(t, 1, c.Len())
}

func TestLRUDoesNotCacheErrors(t *testing.T) {
	boom := errors.New("boom")
	var attempts int
	c, err := cachex.NewLRU(2, func(k string) (string, error) {
		attempts++
		if attempts == 1 {
			return "", boom
		}
		return "ok:" + k, nil
	})
	require.NoError(t, err)

	_, err = c.Get("x")
	assert.ErrorIs(t, err, boom)
	assert.Equal(t, 0, c.Len())

	v, err := c.Get("x")
	require.NoError(t, err)
	assert.Equal(t, "ok:x", v)
	assert.Equal(t, 2, attempts)
	assert.Equal(t, 1, c.Len())
}

func TestLRUConcurrentAccess(t *testing.T) {
	var calls atomic.Int64
	c, err := cachex.NewLRU(16, func(k string) (string, error) {
		calls.Add(1)
		return "val:" + k, nil
	})
	require.NoError(t, err)

	var wg sync.WaitGroup
	for g := range 16 {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for i := range 200 {
				key := fmt.Sprintf("k-%d", (id+i)%24)
				v, err := c.Get(key)
				assert.NoError(t, err)
				assert.Equal(t, "val:"+key, v)
			}
		}(g)
	}
	wg.Wait()

	assert.LessOrEqual(t, c.Len(), 16)
	assert.Greater(t, calls.Load(), int64(0))
}
