// Package bytealg implements byte-oriented search primitives for faststd.
package bytealg

import (
	"encoding/binary"
	"strings"
)

// IndexString returns the byte offset of the first occurrence of needle in text,
// or -1 if absent. An empty needle matches at 0. Like strings.Index it accepts
// arbitrary bytes, including NUL and invalid UTF-8. Worst-case time is
// O(len(text)+len(needle)), with O(1) auxiliary words.
func IndexString(text, needle string) int {
	if len(needle) == 1 {
		return strings.IndexByte(text, needle[0])
	}
	if len(text) <= 64 {
		if hasAVX2 && len(needle) >= 2 && len(needle) <= 32 && len(text)-len(needle) >= 7 {
			// Equal endpoints are weak filters for delimiters and runs.
			last := len(needle) - 1
			gap := last
			if needle[0] == needle[last] {
				gap = 1
				for gap < last && needle[gap] == needle[0] {
					gap++
				}
			}
			return shortAVX2(text, needle, gap)
		}
		return strings.Index(text, needle)
	}
	if len(needle) == 0 || len(needle) >= len(text) {
		return strings.Index(text, needle)
	}
	m := len(needle)
	end := len(text) - m + 1 // exclusive upper bound on candidate starts
	// A single-byte scan has less memory traffic if the first byte is rare.
	pos := 0
	if text[0] != needle[0] {
		pos = strings.IndexByte(text[:end], needle[0])
		if pos < 0 {
			return -1
		}
	} else if text[1] == needle[0] && needle[1] != needle[0] {
		// A repeated first byte cannot begin this pattern at offset zero.
		// The adjacent start is already known, so verify it directly.
		pos = 1
	}
	first := text[pos : pos+m]
	// Use two overlapping words for short candidates. Explicit word
	// loads keep these comparisons inline even for dynamic string lengths.
	if m > 16 || m < 4 {
		if m >= 256 && hasAVX2 {
			if sameLong(first, needle) {
				return pos
			}
		} else if first == needle {
			return pos
		}
	} else if m >= 8 {
		if word64(first) == word64(needle) && word64(first[m-8:]) == word64(needle[m-8:]) {
			return pos
		}
	} else if word32(first) == word32(needle) && word32(first[m-4:]) == word32(needle[m-4:]) {
		return pos
	}
	pos++
	if m >= 512 && m <= 4096 && len(text)-pos >= 128*m {
		// Avoid building the table for a match near the beginning. Include
		// m-1 trailing bytes so the last start in the prefix is covered.
		const prefix = 1024
		if i := filtered(text[:pos+prefix+m-1], needle, pos); i >= 0 {
			return i
		}
		pos += prefix
		pos += skipBlocks(text[pos:], needle)
	}
	return filtered(text, needle, pos)
}

func word64(s string) uint64 { return binary.LittleEndian.Uint64([]byte(s)) }
func word32(s string) uint32 { return binary.LittleEndian.Uint32([]byte(s)) }

// filtered considers every possible start at or after start.
func filtered(text, needle string, start int) int {
	m := len(needle)
	end := len(text) - m + 1
	if start >= end {
		return -1
	}
	// Prefer a different byte from the first, e.g. inside a quoted key.
	gap := m - 1
	for gap > max(m-32, 1) && needle[gap] == needle[0] {
		gap--
	}
	for pos, fails := start, 0; pos < end; {
		var off int
		if hasAVX2 && end-pos >= 32 {
			off = pairAVX2(text[pos:end+gap], gap, needle[0], needle[gap])
		} else {
			off = strings.IndexByte(text[pos+gap:end+gap], needle[gap])
		}
		if off < 0 {
			return -1
		}
		pos += off
		if text[pos:pos+m] == needle {
			return pos
		}
		fails++
		// Sparse matches often share a record prefix, so learn from the
		// right. Dense matches are close to exhausting the budget: keep
		// the first mismatch as the starting point of the wider probe.
		// The full comparison failed, so a mismatch exists.
		if fails == 2 && text[pos] == needle[0] {
			if (pos-start)/2 >= max(m, 64) {
				gap = m - 1
				for text[pos+gap] == needle[gap] {
					gap--
				}
			} else {
				gap = 1
				for text[pos+gap] == needle[gap] {
					gap++
				}
			}
		}
		pos++
		// Charge even a short mismatch as m bytes. Permit a constant number
		// up front and at most one more per m bytes traversed. The floor on
		// the stride also avoids many tiny SIMD calls on dense candidates.
		if fails > 4 && fails-4 > (pos-start)/max(m, 64) {
			return resume(text, needle, pos, gap)
		}
	}
	return -1
}

func resume(text, needle string, pos, gap int) int {
	m := len(needle)
	if hasAVX2 && m >= 3 && m <= 11 && len(text)-m+1-pos >= 32 {
		// The first byte and the learned byte still admit too many starts.
		// Combine the learned byte with the latest mismatch instead.
		j := 1
		for j < m && text[pos-1+j] == needle[j] {
			j++
		}
		if j < m && j != gap {
			lo, hi := min(j, gap), max(j, gap)
			end := len(text) - m + 1
			d := pairAVX2(text[pos+lo:end+hi], hi-lo, needle[lo], needle[hi])
			if d < 0 {
				return -1
			}
			pos += d
		}
	}
	if m > 11 {
		// Try a contiguous fragment containing the learned mismatch.
		// Cap overlapping retries even on a tiny alphabet.
		const width = 8
		k := min(gap, m-width)
		end := len(text) - m + 1
		for range 3 {
			if pos >= end {
				return -1
			}
			d := strings.Index(text[pos+k:end+k+width-1], needle[k:k+width])
			if d < 0 {
				return -1
			}
			pos += d
			if text[pos:pos+m] == needle {
				return pos
			}
			pos++
		}
	}
	var i int
	if len(needle) <= 63 {
		// Bounded pattern length makes even exhaustive search linear.
		i = strings.Index(text[pos:], needle)
	} else {
		i = twoWay(text[pos:], needle)
	}
	if i >= 0 {
		return pos + i
	}
	return -1
}
