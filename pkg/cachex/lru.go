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

type lruEntry[K comparable, V any] struct {
	key   K
	value V
}

// LRU is a concurrency-safe, fixed-capacity LRU in-memory cache.
type LRU[K comparable, V any] struct {
	mu      sync.Mutex
	source  func(K) (V, error)
	maxSize int
	items   map[K]*list.Element
	order   *list.List
}

// NewLRU returns a new LRU cache holding at most size entries.
// On a cache miss, source is called to load the value; errors are not cached.
func NewLRU[K comparable, V any](size int, source func(K) (V, error)) (*LRU[K, V], error) {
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
		oldest := c.order.Back()
		c.order.Remove(oldest)
		delete(c.items, oldest.Value.(*lruEntry[K, V]).key)
	}
	return val, nil
}
