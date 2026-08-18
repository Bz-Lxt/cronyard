package idgen

import (
	"fmt"
	"sync/atomic"

	"github.com/Bz-Lxt/cronyard/clock"
	"github.com/Bz-Lxt/cronyard/digest"
)

// seq is a process-wide counter that guarantees ids minted in the same
// second are still distinct.
var seq uint64

// Next mints a stable opaque id for the given prefix.
func Next(prefix string, clk clock.Clock) string {
	if clk == nil {
		clk = clock.Beijing{}
	}
	n := atomic.AddUint64(&seq, 1)
	raw := fmt.Sprintf("%s|%s|%d", prefix, clock.Format(clk.Now()), n)
	return digest.SumString(raw)
}

// Short returns the first n bytes of an id.
func Short(id string) string { return digest.Short(id, 16) }

// SetSeq resets the process-wide counter to a known value; tests use it to
// make id ordering predictable across runs.
func SetSeq(v uint64) { atomic.StoreUint64(&seq, v) }

// CurrSeq returns the current counter value.
func CurrSeq() uint64 { return atomic.LoadUint64(&seq) }
