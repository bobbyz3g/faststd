package bytealg

import (
	"math/rand/v2"
	"strings"
	"testing"
)

func check(t *testing.T, s, p string) {
	t.Helper()
	want := strings.Index(s, p)
	assert := func(name string, got int) {
		if got != want {
			t.Fatalf("%s: got %d, want %d (n=%d m=%d text=%.128q needle=%.128q)", name, got, want, len(s), len(p), s, p)
		}
	}
	assert("IndexString", IndexString(s, p))
	if len(p) != 0 {
		assert("Two-Way", twoWay(s, p))
	}
	if len(p) >= 2 && len(p) <= len(s) {
		assert("filtered", filtered(s, p, 0))
	}
}

func TestIndex(t *testing.T) {
	t.Logf("AVX2 enabled: %t", hasAVX2)
	for _, tc := range [][2]string{
		{"", ""}, {"", "x"}, {"x", ""}, {"x", "x"}, {"foo", "food"},
		{"aaaaa", "aaa"}, {"abababa", "ababa"}, {"abc", "abd"},
		{strings.Repeat("a", 96), strings.Repeat("a", 97)},
		{"こんにちは，世界", "世界"}, {"\x00\xff\xc0\x80", "\xff\xc0"},
		{strings.Repeat("中文搜索", 99) + "🦊", "搜索🦊"},
		{strings.Repeat("xyz", 300) + "xyz", "xyZ"},
		{strings.Repeat("aba", 4096) + "abbaba", "abbaba"},
		{strings.Repeat("a", 8192), strings.Repeat("a", 4096) + "b"},
		{strings.Repeat("aaac", 4096) + "aaabaaaa", "aaabaaaa"},
		{strings.Repeat("ac", 500) + strings.Repeat("ab", 500), strings.Repeat("ab", 33)},
		{strings.Repeat("abc", 4096) + "x" + strings.Repeat("abc", 4096), strings.Repeat("abc", 4097)},
	} {
		check(t, tc[0], tc[1])
	}
}

func TestLongSkips(t *testing.T) {
	// Cross the table thresholds, prefix cut, skip strides, and last start.
	// The first byte is also present in the padding so the first-byte
	// shortcut cannot hide a missed alignment.
	for _, m := range []int{511, 512, 513, 1000, 4095, 4096, 4097} {
		p := "a" + strings.Repeat("b", m-2) + "z"
		n := 130 * m
		for _, i := range []int{1, 1023, 1024, 1025, 1026, 1024 + m - 1, 1024 + m, n - m - 1, n - m} {
			s := strings.Repeat("a", i) + p + strings.Repeat("c", n-m-i)
			check(t, s, p)
		}
	}
}

func TestBinaryAlphabet(t *testing.T) {
	// All binary strings of length <= 10 against all patterns of length <= 6.
	words := []string{""}
	for i := range (1 << 10) - 1 {
		words = append(words, words[i]+"a", words[i]+"b")
	}
	for _, s := range words {
		for _, p := range words[:127] {
			check(t, s, p)
		}
	}
}

func TestBoundaryHits(t *testing.T) {
	for _, m := range []int{2, 3, 7, 15, 16, 31, 32, 33, 63, 64, 65, 127, 257, 1024} {
		p := "a" + strings.Repeat("c", m-2) + "b"
		for _, count := range []int{1, 31, 32, 33, 63, 64, 65, 95, 96, 97, 127, 128, 129, 193} {
			for i := range count {
				s := strings.Repeat("x", i) + p + strings.Repeat("y", count-1-i)
				check(t, s, p)
			}
		}
	}
}

func TestPair(t *testing.T) {
	if !hasAVX2 {
		t.Skip("AVX2 unavailable")
	}
	for _, gap := range []int{1, 2, 15, 32, 63, 64, 65, 257} {
		for n := 32; n <= 196; n++ {
			// Include matches immediately outside the slice and a second
			// in-bounds hit to check ordering within and across mask words.
			pad := n % 32
			buf := make([]byte, pad+n+gap+1)
			buf[pad+n], buf[pad+n+gap] = 1, 1
			s := buf[pad : pad+n+gap]
			if got := pairAVX2(string(s), gap, 1, 1); got != -1 {
				t.Fatalf("out-of-range hit %d, gap %d n %d", got, gap, n)
			}
			for i := n - 1; i >= 0; i-- {
				s[i], s[i+gap] = 1, 1
				if got := pairAVX2(string(buf)[pad:pad+len(s)], gap, 1, 1); got != i {
					t.Fatalf("got %d, want %d, gap %d n %d", got, i, gap, n)
				}
			}
		}
	}
}

func TestRandom(t *testing.T) {
	r := rand.New(rand.NewPCG(16, 72))
	for i := range 12000 {
		n := r.IntN(2048)
		m := r.IntN(1 + n/2)
		size := []int{1, 2, 3, 4, 8, 26, 256}[i%7]
		buf := make([]byte, n+m)
		for j := range buf {
			buf[j] = byte(r.IntN(size))
		}
		if i%3 != 0 {
			copy(buf[r.IntN(n-m+1):], buf[n:])
		}
		check(t, string(buf[:n]), string(buf[n:]))
	}
}

func FuzzIndex(f *testing.F) {
	f.Add("", "")
	f.Add("hello world", "world")
	f.Add(strings.Repeat("ab", 80)+"axba", "axba")
	f.Add(strings.Repeat("\xff\x00", 120), "\x00\xff\x00")
	f.Add(strings.Repeat("axxa", 120)+"axya", "axya")
	f.Fuzz(func(t *testing.T, s, p string) {
		check(t, s, p)
	})
}
