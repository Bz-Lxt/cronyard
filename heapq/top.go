package heapq

// TopN keeps the N largest items pushed at it; useful for the ops page's
// recent-errors view where the "largest" priority is recency.
type TopN struct {
	cap int
	h   *Heap
}

// NewTopN returns a TopN that retains cap items.
func NewTopN(cap int) *TopN {
	if cap <= 0 {
		cap = 10
	}
	return &TopN{cap: cap, h: New()}
}

// Push considers an item for retention. When the buffer is full, the
// smallest item is evicted to make room when the candidate outranks it.
func (t *TopN) Push(it Item) {
	if t.h.Len() < t.cap {
		// Negate the priority so the heap is a min-heap of the "largest".
		t.h.Push(Item{Payload: it.Payload, Priority: -it.Priority})
		return
	}
	if -it.Priority > t.h.items[0].Priority {
		_, _ = t.h.Pop()
		t.h.Push(Item{Payload: it.Payload, Priority: -it.Priority})
	}
}

// Sorted returns the retained items largest-first.
func (t *TopN) Sorted() []Item {
	tmp := New()
	for _, it := range t.h.Items() {
		tmp.Push(Item{Payload: it.Payload, Priority: -it.Priority})
	}
	out := make([]Item, 0, tmp.Len())
	for {
		it, ok := tmp.Pop()
		if !ok {
			break
		}
		out = append(out, it)
	}
	return out
}

// Len reports the retained count.
func (t *TopN) Len() int { return t.h.Len() }

// Cap reports the configured capacity.
func (t *TopN) Cap() int { return t.cap }
