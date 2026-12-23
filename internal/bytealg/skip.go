package bytealg

// skipBlocks eliminates a prefix of candidate starts on long inputs. The
// table lives in this stack frame only. The caller limits setup to cases
// where the cost is small relative to a complete scan.
func skipBlocks(text, needle string) int {
	// A 13-bit hash of adjacent bytes. Collisions can only reduce skipping.
	var present [128]uint64
	for j := 1; j < len(needle); j++ {
		h := uint16(needle[j-1])<<5 ^ uint16(needle[j])
		present[h>>6] |= 1 << (h & 63)
	}
	pos := 0
	for pos <= len(text)-len(needle) {
		j := pos + len(needle) - 2
		// If the pair at j is absent, every alignment in [pos,j] must
		// fail, since all of them contain that same adjacent pair.
		for attempts := 0; ; attempts++ {
			h := uint16(text[j])<<5 ^ uint16(text[j+1])
			if present[h>>6]&(1<<(h&63)) == 0 {
				pos = j + 1
				break
			}
			if attempts == 11 {
				return pos // saturated table, small alphabet or a real match
			}
			j -= 2
		}
	}
	return pos
}
