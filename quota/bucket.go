package quota

// Bucket is a simple sliding-window counter used to throttle bursts of
// tick work. It is a coarse approximation, not a hard guarantee.
type Bucket struct {
	limit int
	have  int
}

// NewBucket returns a bucket that allows limit tokens before draining.
func NewBucket(limit int) *Bucket {
	if limit <= 0 {
		limit = 1
	}
	return &Bucket{limit: limit, have: limit}
}

// Take attempts to consume one token, reporting whether it succeeded.
func (b *Bucket) Take() bool {
	if b.have <= 0 {
		return false
	}
	b.have--
	return true
}

// Refill tops the bucket back up to its limit.
func (b *Bucket) Refill() { b.have = b.limit }

// Have reports the current token count.
func (b *Bucket) Have() int { return b.have }

// Limit reports the configured capacity.
func (b *Bucket) Limit() int { return b.limit }

// Empty reports whether the bucket is out of tokens.
func (b *Bucket) Empty() bool { return b.have <= 0 }

// Drain sets the bucket to zero tokens.
func (b *Bucket) Drain() { b.have = 0 }
