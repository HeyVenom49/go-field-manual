package patterns

import "container/list"

// LRU is a fixed-size cache that evicts the least recently used entry.
// Pattern: hash map for O(1) lookup + doubly linked list for O(1) "move to
// front" and "remove oldest". (Not safe for concurrent use: add a mutex.)
type LRU struct {
	cap   int
	order *list.List               // front = most recently used
	items map[string]*list.Element // key → its list element
}

type entry struct {
	key   string
	value int
}

func NewLRU(capacity int) *LRU {
	return &LRU{cap: capacity, order: list.New(), items: map[string]*list.Element{}}
}

func (c *LRU) Get(key string) (int, bool) {
	el, ok := c.items[key]
	if !ok {
		return 0, false
	}
	c.order.MoveToFront(el)
	return el.Value.(*entry).value, true
}

func (c *LRU) Put(key string, value int) {
	if el, ok := c.items[key]; ok {
		el.Value.(*entry).value = value
		c.order.MoveToFront(el)
		return
	}
	c.items[key] = c.order.PushFront(&entry{key, value})
	if c.order.Len() > c.cap {
		oldest := c.order.Back()
		c.order.Remove(oldest)
		delete(c.items, oldest.Value.(*entry).key)
	}
}

func (c *LRU) Len() int { return c.order.Len() }
