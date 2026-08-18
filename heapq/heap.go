package heapq

// Heap is a generic min-heap keyed by an int64 priority. The engine uses
// it to order due jobs without re-sorting the whole roster on every tick.
type Heap struct {
	items []Item
}

// Item pairs a payload with its priority.
type Item struct {
	Payload  any
	Priority int64
}

// New returns an empty heap.
func New() *Heap { return &Heap{} }

// Len reports the number of items.
func (h *Heap) Len() int { return len(h.items) }

// Push inserts an item, restoring the heap property by sifting up.
func (h *Heap) Push(it Item) {
	h.items = append(h.items, it)
	h.up(len(h.items) - 1)
}

// Peek returns the smallest item without removing it, or the zero value.
func (h *Heap) Peek() (Item, bool) {
	if len(h.items) == 0 {
		return Item{}, false
	}
	return h.items[0], true
}

// Pop removes and returns the smallest item.
func (h *Heap) Pop() (Item, bool) {
	if len(h.items) == 0 {
		return Item{}, false
	}
	top := h.items[0]
	n := len(h.items) - 1
	h.items[0] = h.items[n]
	h.items = h.items[:n]
	if n > 0 {
		h.down(0)
	}
	return top, true
}

func (h *Heap) up(i int) {
	for i > 0 {
		parent := (i - 1) / 2
		if h.items[i].Priority >= h.items[parent].Priority {
			break
		}
		h.items[i], h.items[parent] = h.items[parent], h.items[i]
		i = parent
	}
}

func (h *Heap) down(i int) {
	n := len(h.items)
	for {
		l := 2*i + 1
		r := 2*i + 2
		smallest := i
		if l < n && h.items[l].Priority < h.items[smallest].Priority {
			smallest = l
		}
		if r < n && h.items[r].Priority < h.items[smallest].Priority {
			smallest = r
		}
		if smallest == i {
			return
		}
		h.items[i], h.items[smallest] = h.items[smallest], h.items[i]
		i = smallest
	}
}

// Clear empties the heap.
func (h *Heap) Clear() { h.items = h.items[:0] }

// Items returns the contents as an unsorted slice, for snapshots.
func (h *Heap) Items() []Item {
	out := make([]Item, len(h.items))
	copy(out, h.items)
	return out
}
