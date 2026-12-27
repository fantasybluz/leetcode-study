package p0146

type LRUCache struct {
	capacity   int
	pos        map[int]*dNode // key -> 串列中的節點
	head, tail *dNode         // 哨兵節點
}

type dNode struct {
	key, val   int
	prev, next *dNode
}

func Constructor(capacity int) LRUCache {
	head, tail := &dNode{}, &dNode{}
	head.next, tail.prev = tail, head
	return LRUCache{capacity: capacity, pos: make(map[int]*dNode), head: head, tail: tail}
}

func (c *LRUCache) Get(key int) int {
	n, ok := c.pos[key]
	if !ok {
		return -1
	}
	c.remove(n) // 用過就移到最前面
	c.addFront(n)
	return n.val
}

func (c *LRUCache) Put(key int, value int) {
	if n, ok := c.pos[key]; ok {
		n.val = value
		c.remove(n)
		c.addFront(n)
		return
	}
	if len(c.pos) == c.capacity {
		lru := c.tail.prev // 最久沒用的在尾端
		c.remove(lru)
		delete(c.pos, lru.key) // 節點存 key 就是為了這裡能反查刪除
	}
	n := &dNode{key: key, val: value}
	c.addFront(n)
	c.pos[key] = n
}

func (c *LRUCache) remove(n *dNode) {
	n.prev.next = n.next
	n.next.prev = n.prev
}

func (c *LRUCache) addFront(n *dNode) {
	n.next = c.head.next
	n.prev = c.head
	c.head.next.prev = n
	c.head.next = n
}
