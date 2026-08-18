package shard

// Split divides a slice of strings into shards buckets keyed by hash.
func Split(keys []string, shards int) [][]string {
	if shards <= 0 {
		shards = 1
	}
	out := make([][]string, shards)
	for _, k := range keys {
		i := Bucket(k, shards)
		out[i] = append(out[i], k)
	}
	return out
}

// Counts tallies how many keys landed in each bucket.
func Counts(keys []string, shards int) []int {
	if shards <= 0 {
		shards = 1
	}
	out := make([]int, shards)
	for _, k := range keys {
		out[Bucket(k, shards)]++
	}
	return out
}

// Balance reports the spread of keys across buckets as a ratio of the
// fullest to the emptiest non-zero bucket. 1.0 means perfectly balanced.
func Balance(keys []string, shards int) float64 {
	if len(keys) == 0 || shards <= 0 {
		return 0
	}
	cs := Counts(keys, shards)
	max, min := 0, -1
	for _, c := range cs {
		if c > max {
			max = c
		}
		if min < 0 || (c > 0 && c < min) {
			min = c
		}
	}
	if max == 0 {
		return 0
	}
	if min <= 0 {
		return 0
	}
	return float64(min) / float64(max)
}
