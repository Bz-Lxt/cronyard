package schedule

import (
	"time"

	"github.com/Bz-Lxt/cronyard/types"
)

// Queue is a min-heap of due jobs ordered by next fire time. The engine
// could consult it to dispatch ticks without re-scanning the whole roster.
type Queue struct {
	items []queueItem
}

type queueItem struct {
	jobID string
	when  time.Time
	spec  types.Spec
}

// NewQueue returns an empty queue.
func NewQueue() *Queue { return &Queue{} }

// Len reports how many jobs are queued.
func (q *Queue) Len() int { return len(q.items) }

// Push adds a job at its next fire time.
func (q *Queue) Push(jobID string, when time.Time, spec types.Spec) {
	q.items = append(q.items, queueItem{jobID: jobID, when: when, spec: spec})
	q.up(len(q.items) - 1)
}

// Peek returns the id and fire time of the soonest job, if any.
func (q *Queue) Peek() (string, time.Time, bool) {
	if len(q.items) == 0 {
		return "", time.Time{}, false
	}
	it := q.items[0]
	return it.jobID, it.when, true
}

// Pop removes and returns the soonest job.
func (q *Queue) Pop() (string, time.Time, types.Spec, bool) {
	if len(q.items) == 0 {
		return "", time.Time{}, types.Spec{}, false
	}
	top := q.items[0]
	n := len(q.items) - 1
	q.items[0] = q.items[n]
	q.items = q.items[:n]
	if n > 0 {
		q.down(0)
	}
	return top.jobID, top.when, top.spec, true
}

func (q *Queue) up(i int) {
	for i > 0 {
		parent := (i - 1) / 2
		if !q.items[i].when.Before(q.items[parent].when) {
			break
		}
		q.items[i], q.items[parent] = q.items[parent], q.items[i]
		i = parent
	}
}

func (q *Queue) down(i int) {
	n := len(q.items)
	for {
		l := 2*i + 1
		r := 2*i + 2
		smallest := i
		if l < n && q.items[l].when.Before(q.items[smallest].when) {
			smallest = l
		}
		if r < n && q.items[r].when.Before(q.items[smallest].when) {
			smallest = r
		}
		if smallest == i {
			return
		}
		q.items[i], q.items[smallest] = q.items[smallest], q.items[i]
		i = smallest
	}
}

// Clear empties the queue.
func (q *Queue) Clear() { q.items = q.items[:0] }

// Items returns a shallow copy of the queued jobs.
func (q *Queue) Items() []queueItem {
	out := make([]queueItem, len(q.items))
	copy(out, q.items)
	return out
}
