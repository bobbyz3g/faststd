package strings_test

import (
	"fmt"
	"strings"
	"testing"

	faststrings "github.com/bobbyz3g/faststd/strings"
)

func ExampleIndex() {
	fmt.Println(faststrings.Index("你好，Go", "Go"))
	fmt.Println(faststrings.Index("abc", "d"))
	// Output:
	// 9
	// -1
}

func TestIndex(t *testing.T) {
	for _, tc := range []struct {
		s, substr string
		want      int
	}{
		{"", "", 0},
		{"", "x", -1},
		{"abc", "", 0},
		{"abc", "abc", 0},
		{"abc", "abcd", -1},
		{"abababa", "aba", 0},
		{"aababab", "abab", 1},
		{"嗨，Go", "Go", 6},
		{"\xff\x00\xfe\x80", "\x00\xfe", 1},
		{"é", "\xa9", 1},
		{"e\u0301", "é", -1},
	} {
		if got := faststrings.Index(tc.s, tc.substr); got != tc.want {
			t.Errorf("Index(%q, %q) = %d, want %d", tc.s, tc.substr, got, tc.want)
		}
	}
}

func check(t *testing.T, s, p string) {
	t.Helper()
	if got, want := faststrings.Index(s, p), strings.Index(s, p); got != want {
		t.Fatalf("Index(%.64q, %.64q) = %d, want %d (n=%d, m=%d)", s, p, got, want, len(s), len(p))
	}
}

func TestAllocations(t *testing.T) {
	for _, tc := range append(workloads(), extraCases()...) {
		if got := testing.AllocsPerRun(100, func() { faststrings.Index(tc.text, tc.needle) }); got != 0 {
			t.Errorf("%s allocated %v times per call", tc.name, got)
		}
	}
}
