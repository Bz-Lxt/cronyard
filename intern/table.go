package intern

import "sync"

// Table interns strings so that frequently-repeated values share a backing
// allocation. The scheduler uses it for job ids and exprs that recur in
// the in-memory event ring.
type Table struct {
	mu sync.Mutex
	m  map[string]string
}

// New returns an empty interning table.
func New() *Table { return &Table{m: map[string]string{}} }

// Intern returns a shared copy of s, adding it to the table if absent.
func (t *Table) Intern(s string) string {
	t.mu.Lock()
	defer t.mu.Unlock()
	if v, ok := t.m[s]; ok {
		return v
	}
	v := string([]byte(s))
	t.m[s] = v
	return v
}

// Len reports how many distinct strings are interned.
func (t *Table) Len() int {
	t.mu.Lock()
	defer t.mu.Unlock()
	return len(t.m)
}

// Has reports whether s is already interned.
func (t *Table) Has(s string) bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	_, ok := t.m[s]
	return ok
}

// Clear empties the table.
func (t *Table) Clear() {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.m = map[string]string{}
}
