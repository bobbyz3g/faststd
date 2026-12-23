package bytealg

import (
	"strings"
	"testing"
)

func TestShortWindows(t *testing.T) {
	// Vary both vector widths, the overlap of the head and tail, and
	// the alignment of the subslice. Use high bytes and an interior NUL.
	for n := 2; n <= 66; n++ {
		for m := 2; m <= min(n, 34); m++ {
			p := "\xff" + strings.Repeat("\x00", m-2) + "\xfe"
			for i := 0; i <= n-m; i++ {
				pad := (i + n + m) % 32
				buf := p + strings.Repeat("x", pad+i) + p + strings.Repeat("x", n-m-i) + p
				check(t, buf[m+pad:m+pad+n], p)
			}
			// The sole differing byte may appear at either edge of the
			// interior or in the middle. Include a hit at the final offset.
			if m > 2 {
				for _, j := range []int{1, m / 2, m - 2} {
					q := strings.Repeat("a", j) + "b" + strings.Repeat("a", m-j-1)
					check(t, strings.Repeat("a", n), q)
					check(t, strings.Repeat("a", n-m)+q, q)
				}
			}
		}
	}
}

func TestShortFalseCandidates(t *testing.T) {
	for count := 8; count <= 15; count++ {
		// The high half of an eight-byte SIMD load is zero-filled. A NUL
		// pattern must not turn that padding into a match outside the input.
		check(t, strings.Repeat("x", count+1), "\x00\x00")
		check(t, strings.Repeat("x", count-1)+"\x00\x00", "\x00\x00")
	}
	for m := 3; m <= 32; m++ {
		p := "a" + strings.Repeat("b", m-2) + "a"
		for j := 1; j < m; j++ {
			candidate := []byte(p)
			candidate[j] = 'x'
			// When j > 1 both anchors match. The last byte still needs
			// verification, including for a four-byte pattern.
			s := string(candidate) + strings.Repeat("-", 64-2*m) + p
			check(t, s, p)
			check(t, s[:len(s)-1]+"z", p)
		}
	}
}

func TestSharedStart(t *testing.T) {
	for _, m := range []int{2, 3, 4, 7, 8, 9, 15, 16, 17, 64, 255, 256, 511, 512, 1024, 4096, 4097} {
		p := "ab" + strings.Repeat("z", m-2)
		for _, prefix := range []string{"", "a", "aa", "aaa", "ba"} {
			check(t, prefix+p+strings.Repeat("-", 80)+p, p)
			check(t, prefix+p[:m-1]+"x"+strings.Repeat("-", 80), p)
		}
		// Both offsets match. The first must be reported.
		check(t, strings.Repeat("a", m+80), strings.Repeat("a", m))
	}
}

func TestBlockComparison(t *testing.T) {
	for _, n := range []int{255, 256, 257, 287, 511, 512, 513, 1023, 1024, 1025, 2051} {
		p := "ab" + strings.Repeat("z", n-2)
		// Test a shared slice as well as a distinct but equal copy.
		s := p + "!"
		check(t, s, s[:n])
		check(t, s, strings.Clone(s[:n]))
		for i := range p {
			buf := []byte(p)
			buf[i] ^= 1
			check(t, string(buf)+"!"+p, p)
			if hasAVX2 && n >= 256 && sameLong(string(buf), p) {
				t.Fatalf("missed mismatch at %d of %d", i, n)
			}
		}
	}
}

func TestAlternatingMismatches(t *testing.T) {
	// Changing anchors must preserve the earliest real match, even when
	// both new anchors also occur in a false candidate.
	for _, p := range []string{"ayba", "cybad", "\xffyb\x00", "01234567890"} {
		x, y := []byte(p), []byte(p)
		x[1] ^= 1
		y[2] ^= 1
		for count := 0; count <= 80; count++ {
			s := strings.Repeat(string(x)+string(y), count)
			check(t, s, p)
			check(t, s+p, p)
			check(t, s+"!"+p[1:]+p+s+p, p)
		}
	}
}
