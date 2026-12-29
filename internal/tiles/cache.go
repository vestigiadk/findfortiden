package tiles

import (
	"container/list"
	"sync"
)

// cache gemmer de senest brugte felter op til en samlet størrelse.
type cache struct {
	mu        sync.Mutex
	max, size int
	order     *list.List // nyeste først
	items     map[string]*list.Element
}

type entry struct {
	name string
	body []byte
}

func newCache(maxSize int) *cache {
	return &cache{max: maxSize, order: list.New(), items: map[string]*list.Element{}}
}

func (c *cache) get(name string) ([]byte, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	e, ok := c.items[name]
	if !ok {
		return nil, false
	}
	c.order.MoveToFront(e)
	return e.Value.(entry).body, true
}

func (c *cache) put(name string, body []byte) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if _, ok := c.items[name]; ok || len(body) > c.max {
		return
	}
	c.items[name] = c.order.PushFront(entry{name, body})
	for c.size += len(body); c.size > c.max; {
		last := c.order.Remove(c.order.Back()).(entry)
		delete(c.items, last.name)
		c.size -= len(last.body)
	}
}
