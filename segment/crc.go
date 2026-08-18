package segment

func crc32(body []byte) uint32 {
	var n uint32 = 0xFFFFFFFF
	for _, b := range body {
		n ^= uint32(b)
		for i := 0; i < 8; i++ {
			if n&1 == 1 {
				n = (n >> 1) ^ 0xEDB88320
			} else {
				n >>= 1
			}
		}
	}
	return n ^ 0xFFFFFFFF
}

// Verify computes the CRC32 of a body so callers can store it separately.
func Verify(body []byte) uint32 { return crc32(body) }

// Check reports whether a body matches an expected CRC.
func Check(body []byte, want uint32) bool { return crc32(body) == want }
