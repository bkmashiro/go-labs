package linkedlist

// node is the internal doubly-linked list element.
type node[T any] struct {
	value      T
	prev, next *node[T]
}

// Node is a public handle to an element in the list.
// Value holds the element's value.
type Node[T any] struct {
	Value T     // public value
	n     *node[T]
	l     *List[T]
}

// Next returns the next Node, or nil if this is the last element.
func (nd *Node[T]) Next() *Node[T] {
	nxt := nd.n.next
	// nxt is the tail sentinel when it has no next pointer (next==nil means sentinel)
	if nxt == nil || nxt.next == nil {
		return nil
	}
	return &Node[T]{Value: nxt.value, n: nxt, l: nd.l}
}

// Prev returns the previous Node, or nil if this is the first element.
func (nd *Node[T]) Prev() *Node[T] {
	prv := nd.n.prev
	// prv is the head sentinel when it has no prev pointer (prev==nil means sentinel)
	if prv == nil || prv.prev == nil {
		return nil
	}
	return &Node[T]{Value: prv.value, n: prv, l: nd.l}
}

// List is a generic doubly-linked list using sentinel head and tail nodes.
type List[T any] struct {
	head *node[T] // sentinel head; head.next = first real node
	tail *node[T] // sentinel tail; tail.prev = last real node
	len  int
}

// New creates and returns an empty List.
func New[T any]() *List[T] {
	l := &List[T]{
		head: &node[T]{},
		tail: &node[T]{},
	}
	l.head.next = l.tail
	l.tail.prev = l.head
	return l
}

// Of creates a List pre-populated with the given elements (front to back).
func Of[T any](elems ...T) *List[T] {
	l := New[T]()
	for _, e := range elems {
		l.PushBack(e)
	}
	return l
}

// insert links newN between a and b.
func (l *List[T]) insert(a, newN, b *node[T]) {
	a.next = newN
	newN.prev = a
	newN.next = b
	b.prev = newN
	l.len++
}

// removeNode unlinks n from the list.
func (l *List[T]) removeNode(n *node[T]) {
	n.prev.next = n.next
	n.next.prev = n.prev
	n.prev = nil
	n.next = nil
	l.len--
}

// PushFront inserts v at the front of the list and returns its Node.
func (l *List[T]) PushFront(v T) *Node[T] {
	n := &node[T]{value: v}
	l.insert(l.head, n, l.head.next)
	return &Node[T]{Value: v, n: n, l: l}
}

// PushBack inserts v at the back of the list and returns its Node.
func (l *List[T]) PushBack(v T) *Node[T] {
	n := &node[T]{value: v}
	l.insert(l.tail.prev, n, l.tail)
	return &Node[T]{Value: v, n: n, l: l}
}

// PopFront removes and returns the front element. Returns false if empty.
func (l *List[T]) PopFront() (T, bool) {
	if l.len == 0 {
		var zero T
		return zero, false
	}
	n := l.head.next
	l.removeNode(n)
	return n.value, true
}

// PopBack removes and returns the back element. Returns false if empty.
func (l *List[T]) PopBack() (T, bool) {
	if l.len == 0 {
		var zero T
		return zero, false
	}
	n := l.tail.prev
	l.removeNode(n)
	return n.value, true
}

// Front returns the front Node without removing it. Returns false if empty.
func (l *List[T]) Front() (*Node[T], bool) {
	if l.len == 0 {
		return nil, false
	}
	n := l.head.next
	return &Node[T]{Value: n.value, n: n, l: l}, true
}

// Back returns the back Node without removing it. Returns false if empty.
func (l *List[T]) Back() (*Node[T], bool) {
	if l.len == 0 {
		return nil, false
	}
	n := l.tail.prev
	return &Node[T]{Value: n.value, n: n, l: l}, true
}

// InsertBefore inserts v immediately before node nd and returns the new Node.
func (l *List[T]) InsertBefore(nd *Node[T], v T) *Node[T] {
	newN := &node[T]{value: v}
	l.insert(nd.n.prev, newN, nd.n)
	return &Node[T]{Value: v, n: newN, l: l}
}

// InsertAfter inserts v immediately after node nd and returns the new Node.
func (l *List[T]) InsertAfter(nd *Node[T], v T) *Node[T] {
	newN := &node[T]{value: v}
	l.insert(nd.n, newN, nd.n.next)
	return &Node[T]{Value: v, n: newN, l: l}
}

// Remove removes the given node from the list.
func (l *List[T]) Remove(nd *Node[T]) {
	l.removeNode(nd.n)
}

// Len returns the number of elements in the list.
func (l *List[T]) Len() int {
	return l.len
}

// IsEmpty returns true if the list has no elements.
func (l *List[T]) IsEmpty() bool {
	return l.len == 0
}

// Clear removes all elements from the list.
func (l *List[T]) Clear() {
	l.head.next = l.tail
	l.tail.prev = l.head
	l.len = 0
}

// Each iterates front-to-back, calling fn for each value.
// If fn returns false, iteration stops.
func (l *List[T]) Each(fn func(v T) bool) {
	cur := l.head.next
	for cur != l.tail {
		next := cur.next // capture before fn could mutate
		if !fn(cur.value) {
			return
		}
		cur = next
	}
}

// Collect returns all values front-to-back as a slice.
func (l *List[T]) Collect() []T {
	out := make([]T, 0, l.len)
	l.Each(func(v T) bool {
		out = append(out, v)
		return true
	})
	return out
}

// Reverse reverses the list in-place.
func (l *List[T]) Reverse() {
	if l.len <= 1 {
		return
	}
	cur := l.head.next
	for cur != l.tail {
		cur.prev, cur.next = cur.next, cur.prev
		cur = cur.prev // move to what was originally next
	}
	// swap the real first and last references from sentinels
	l.head.next, l.tail.prev = l.tail.prev, l.head.next
	// fix sentinel back-links
	l.head.next.prev = l.head
	l.tail.prev.next = l.tail
}
