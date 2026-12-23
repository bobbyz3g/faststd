// Package strings provides optimized string operations with the same
// byte-oriented semantics as their Go standard library counterparts.
package strings

import "github.com/bobbyz3g/faststd/internal/bytealg"

// Index returns the byte offset of the first occurrence of substr in s,
// or -1 if substr is absent. An empty substr matches at 0.
// Both arguments may contain arbitrary bytes, including invalid UTF-8.
func Index(s, substr string) int {
	return bytealg.IndexString(s, substr)
}
