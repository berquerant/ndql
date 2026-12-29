package cachex

import (
	"container/list"
	"errors"
	"fmt"
	"sync"
)

var (
	// ErrInvalidSize is returned by NewLRU when size is less than 1.
	ErrInvalidSize = errors.New("InvalidSize")
	// ErrNoSource is returned by NewLRU when source is nil.
	ErrNoSource = errors.New("NoSource")
)

// Source loads a value for key on a cache miss.
type Source[K comparable, V any] func(key K) (V, error)

type lruEntry[K comparable, V any] struct {
	key   K
	value V
}

// LRU is a concurrency-safe, fixed-capacity LRU in-memory cache.
type LRU[K comparable, V any] struct {
	mu      sync.Mutex
	source  Source[K, V]
	maxSize int
	items   map[K]*list.Element
	order   *list.List
}

// NewLRU returns a new LRU cache holding at most size entries.
// On a cache miss, source is called to load the value; errors are not cached.
func NewLRU[K comparable, V any](size int, source Source[K, V]) (*LRU[K, V], error) {
	if source == nil {
		return nil, ErrNoSource
	}
	if size < 1 {
		return nil, fmt.Errorf("%w: LRU size must be positive", ErrInvalidSize)
	}
	return &LRU[K, V]{
		source:  source,
		maxSize: size,
		items:   make(map[K]*list.Element, size),
		order:   list.New(),
	}, nil
}

// Get returns the cached value for key, or loads and caches it using source.
func (c *LRU[K, V]) Get(key K) (V, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if elem, ok := c.items[key]; ok {
		c.order.MoveToFront(elem)
		return elem.Value.(*lruEntry[K, V]).value, nil
	}

	val, err := c.source(key)
	if err != nil {
		var zero V
		return zero, err
	}

	elem := c.order.PushFront(&lruEntry[K, V]{key: key, value: val})
	c.items[key] = elem
	if c.order.Len() > c.maxSize {
		if oldest := c.order.Back(); oldest != nil {
			c.order.Remove(oldest)
			delete(c.items, oldest.Value.(*lruEntry[K, V]).key)
		}
	}
	return val, nil
}

// Len returns the number of entries currently stored in the cache.
func (c *LRU[K, V]) Len() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.order.Len()
}
