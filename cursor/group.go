package cursor

import "github.com/Bz-Lxt/cronyard/types"

// GroupCursor paginates a grouped view: every page returns one batch per
// job id, so the ops page can show progress across many jobs at once.
type GroupCursor struct {
	groups map[string][]types.Run
	keys   []string
	pos    int
	limit  int
}

// NewGroup builds a GroupCursor from a bucket of runs.
func NewGroup(runs []types.Run, limit int) *GroupCursor {
	if limit <= 0 {
		limit = 5
	}
	g := &GroupCursor{groups: Group(runs), limit: limit}
	for k := range g.groups {
		g.keys = append(g.keys, k)
	}
	return g
}

// Next returns the next batch of runs, one per job.
func (g *GroupCursor) Next() []types.Run {
	out := make([]types.Run, 0, g.limit)
	for len(out) < g.limit && g.pos < len(g.keys) {
		key := g.keys[g.pos]
		bucket := g.groups[key]
		if len(bucket) == 0 {
			g.pos++
			continue
		}
		out = append(out, bucket[0])
		g.groups[key] = bucket[1:]
		if len(g.groups[key]) == 0 {
			g.pos++
		}
	}
	return out
}

// Jobs returns the ids that still have runs left to visit.
func (g *GroupCursor) Jobs() []string {
	out := make([]string, 0, len(g.keys))
	for _, k := range g.keys {
		if len(g.groups[k]) > 0 {
			out = append(out, k)
		}
	}
	return out
}

// Empty reports whether every job's bucket is drained.
func (g *GroupCursor) Empty() bool {
	for _, bucket := range g.groups {
		if len(bucket) > 0 {
			return false
		}
	}
	return true
}
