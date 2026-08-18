package shard

import (
	"hash/fnv"
)

// Bucket assigns a name to a shard bucket by hashing the key.
func Bucket(key string, shards int) int {
	if shards <= 0 {
		return 0
	}
	h := fnv.New32a()
	_, _ = h.Write([]byte(key))
	return int(h.Sum32()) % shards
}

// Name formats a shard directory name.
func Name(idx int) string {
	return shardName(idx)
}

func shardName(idx int) string {
	const digits = "0123456789abcdef"
	if idx < 0 {
		return ""
	}
	if idx == 0 {
		return "shard-00"
	}
	out := []byte("shard-")
	hex := []byte{}
	for idx > 0 {
		hex = append([]byte{digits[idx%16]}, hex...)
		idx /= 16
	}
	if len(hex) < 2 {
		hex = append([]byte{'0'}, hex...)
	}
	return string(append(out, hex...))
}
