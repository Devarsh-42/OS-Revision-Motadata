// LRU cache: when the cache is full, drop the item that was used longest ago.
package main

import (
	"container/list"
	"fmt"
)

type entry struct {
	key, value string
}

type Cache struct {
	capacity int
	order    *list.List               // most recently used at the front
	items    map[string]*list.Element // finds an item without searching the list
}

func NewCache(capacity int) *Cache {
	return &Cache{capacity: capacity, order: list.New(), items: map[string]*list.Element{}}
}

func (c *Cache) Get(key string) (string, bool) {
	element, ok := c.items[key]
	if !ok {
		return "", false
	}
	c.order.MoveToFront(element) // it has just been used
	return element.Value.(entry).value, true
}

func (c *Cache) Put(key, value string) {
	if element, ok := c.items[key]; ok {
		element.Value = entry{key, value}
		c.order.MoveToFront(element)
		return
	}
	if c.order.Len() == c.capacity {
		// The item at the back is the least recently used.
		oldest := c.order.Back()
		c.order.Remove(oldest)
		delete(c.items, oldest.Value.(entry).key)
		fmt.Println("  cache full, evicted", oldest.Value.(entry).key)
	}
	c.items[key] = c.order.PushFront(entry{key, value})
}

func main() {
	cache := NewCache(2) // not safe for concurrent use: add a mutex for that

	put := func(key, value string) {
		fmt.Printf("put %s\n", key)
		cache.Put(key, value)
	}
	get := func(key string) {
		value, ok := cache.Get(key)
		fmt.Printf("get %s -> %q found=%v\n", key, value, ok)
	}

	put("user:1", "Asha")
	put("user:2", "Ravi")
	get("user:1") // makes user:2 the least recently used
	put("user:3", "Meera")
	get("user:2")
	get("user:1")
}
