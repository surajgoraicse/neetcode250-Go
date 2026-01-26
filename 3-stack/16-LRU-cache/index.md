

An **LRU Cache** works like this:
- You have limited space (`capacity`)
- Whenever you **use** a key (`get` or `put`), it becomes **most recently used**
- When cache is full and a new key comes:  
    👉 **remove the least recently used key**

💡 Real-world analogy:  
Think of **browser tabs**:
- Recently visited tabs stay
- Old unused tabs get closed when memory is full


## High-Level Algorithm

### `get(key)`

1. If key not in map → return -1
2. Move node to **front** (recently used)
3. Return value

### `put(key, value)`

1. If key exists:
    - Update value
    - Move node to front
2. Else:
    - If cache is full:
        - Remove tail (LRU)
        - Delete from map
    - Insert new node at front
    - Add to map


## solution : 

### Initialization
1. Create empty map
2. Create dummy `head` and `tail`
3. Connect `head ↔ tail`
4. Size = 0
    
### Add Node to Front
1. Insert node right after `head`
2. Update pointers
### Remove Node
1. Fix `prev.next`
2. Fix `next.prev`

```go
package main

// Node represents one cache entry
type Node struct {
	key   int
	value int
	prev  *Node
	next  *Node
}

// LRUCache structure
type LRUCache struct {
	capacity int
	cache    map[int]*Node
	head     *Node // dummy head
	tail     *Node // dummy tail
}

// Constructor initializes the LRU cache
func Constructor(capacity int) LRUCache {
	head := &Node{}
	tail := &Node{}

	// Connect dummy nodes
	head.next = tail
	tail.prev = head

	return LRUCache{
		capacity: capacity,
		cache:    make(map[int]*Node),
		head:     head,
		tail:     tail,
	}
}

// Get returns the value if key exists
func (l *LRUCache) Get(key int) int {
	node, exists := l.cache[key]
	if !exists {
		return -1
	}

	// Move accessed node to front (most recently used)
	l.remove(node)
	l.addToFront(node)

	return node.value
}

// Put inserts or updates the value
func (l *LRUCache) Put(key int, value int) {
	if node, exists := l.cache[key]; exists {
		// Update value
		node.value = value

		// Move to front
		l.remove(node)
		l.addToFront(node)
		return
	}

	// If capacity exceeded, remove LRU
	if len(l.cache) == l.capacity {
		lru := l.tail.prev // least recently used
		l.remove(lru)
		delete(l.cache, lru.key)
	}

	// Insert new node
	newNode := &Node{
		key:   key,
		value: value,
	}
	l.cache[key] = newNode
	l.addToFront(newNode)
}

// addToFront inserts node right after head
func (l *LRUCache) addToFront(node *Node) {
	node.prev = l.head
	node.next = l.head.next

	l.head.next.prev = node
	l.head.next = node
}

// remove deletes a node from the list
func (l *LRUCache) remove(node *Node) {
	node.prev.next = node.next
	node.next.prev = node.prev
}
```

| Operation | Time Complexity | Space Complexity |
| --------- | --------------- | ---------------- |
| get       | O(1)            | O(1)             |
| put       | O(1)            | O(1)             |
| overall   | —               | O(capacity)      |