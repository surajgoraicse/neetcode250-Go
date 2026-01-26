package cache

import (
	"container/list"
)

type LRUCache struct {
	mp  map[int]*list.Element
	cap int
	ll  *list.List
}

type Node struct {
	value int
	key   int
}

func Constructor(capacity int) LRUCache {
	li := list.New()
	return LRUCache{
		mp:  make(map[int]*list.Element),
		cap: capacity,
		ll:  li,
	}
}

func (this *LRUCache) Get(key int) int {
	if val, exist := this.mp[key]; exist {
		this.ll.MoveToFront(val)
		return val.Value.(*Node).value
	}
	return -1
}

func (this *LRUCache) Put(key int, value int) {
	// check if it exist
	val, exist := this.mp[key]
	node := &Node{
		key:   key,
		value: value,
	}

	// if exist then update the value and place it in the front of the ll
	// otherwise create a new entry in both ll and map
	// check the capacity also
	if exist {
		val.Value.(*Node).value = value
		this.ll.MoveToFront(val)
	} else {
		if this.cap == len(this.mp) {
			delete(this.mp, this.ll.Back().Value.(*Node).key)
			this.ll.Remove(this.ll.Back())
		}
		e := this.ll.PushFront(node)
		this.mp[key] = e
	}
}
