package main

import (
	"errors"
	"fmt"
	"sync"
	"time"
)

type entry struct {
	key        string
	value      any
	expiresAt  time.Time
	prev, next *entry
}

type LRUCache struct {
	capacity   int
	items      map[string]*entry
	head, tail *entry
	mu         sync.Mutex
	defaultTTL time.Duration
}

func NewLRUCache(capacity int, defaultTTL time.Duration) *LRUCache {
	items := make(map[string]*entry)
	head := &entry{}
	tail := &entry{}
	head.next = tail
	tail.prev = head

	return &LRUCache{
		capacity:   capacity,
		items:      items,
		head:       head,
		tail:       tail,
		defaultTTL: defaultTTL,
	}
}

func (c *LRUCache) isExpired(e *entry) bool {
	if e.expiresAt.IsZero() {
		return false
	}
	t := time.Now()
	if e.expiresAt.Before(t) {
		return true
	}
	return false
}

func (c *LRUCache) addToFront(e *entry) {
	oldFirst := c.head.next
	e.prev = c.head
	e.next = oldFirst
	oldFirst.prev = e
	c.head.next = e
}

func (c *LRUCache) removeEntry(e *entry) {
	prev := e.prev
	next := e.next
	prev.next = next
	next.prev = prev
}

func (c *LRUCache) moveToFront(e *entry) {
	c.removeEntry(e)
	c.addToFront(e)
}

func (c *LRUCache) removeTail() *entry {
	last := c.tail.prev
	c.removeEntry(last)
	delete(c.items, last.key)
	return last
}

func (c *LRUCache) Get(key string) (value any, err error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	e, exists := c.items[key]
	if !exists {
		return nil, errors.New("Not found")
	}
	if c.isExpired(e) {
		c.removeEntry(e)
		delete(c.items, key)
		return nil, errors.New("Given value is expired")
	}
	c.moveToFront(e)
	return e.value, nil
}

func (c *LRUCache) Put(key string, value any) {
	c.mu.Lock()
	defer c.mu.Unlock()

	t := time.Now()
	var expiresAt time.Time
	if c.defaultTTL > 0 {
		expiresAt = t.Add(c.defaultTTL)
	} else {
		expiresAt = time.Time{}
	}

	e, exists := c.items[key]
	if exists {
		e.value = value
		e.expiresAt = expiresAt
		c.moveToFront(e)
		return
	}

	e = &entry{
		key:       key,
		value:     value,
		expiresAt: expiresAt,
	}
	c.addToFront(e)
	c.items[key] = e
	if len(c.items) > c.capacity {
		c.removeTail()
	}
}

func (c *LRUCache) Delete(key string) bool {
	c.mu.Lock()
	defer c.mu.Unlock()

	e, exists := c.items[key]
	if exists {
		c.removeEntry(e)
		delete(c.items, e.key)
	}
	return exists
}

func (c *LRUCache) Len() int {
	c.mu.Lock()
	defer c.mu.Unlock()

	return len(c.items)
}

func main() {
	cache := NewLRUCache(3, 2*time.Second)

	cache.Put("a", 1)
	cache.Put("b", 2)
	cache.Put("c", 3)
	fmt.Printf("Cache length after 3 puts: %d\n", cache.Len())

	val, err := cache.Get("a")
	fmt.Printf("Get 'a': value=%v, err=%v\n", val, err)

	cache.Put("d", 4)
	fmt.Printf("Put 'd' — LRU eviction should remove 'b'\n")

	val, err = cache.Get("b")
	fmt.Printf("Get 'b' (evicted): value=%v, err=%v\n", val, err)

	fmt.Printf("Sleeping 3 seconds for TTL expiration...\n")
	time.Sleep(3 * time.Second)

	val, err = cache.Get("a")
	fmt.Printf("Get 'a' (expired): value=%v, err=%v\n", val, err)

	fmt.Printf("Final cache length: %d\n", cache.Len())
}
