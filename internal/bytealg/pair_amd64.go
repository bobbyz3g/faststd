//go:build !purego

package bytealg

import (
	"unsafe"

	"golang.org/x/sys/cpu"
)

var hasAVX2 = cpu.X86.HasAVX2

// pairAVX2 returns the first i with s[i] == a and s[i+gap] == b, or -1.
// Requires AVX2, gap >= 1 and len(s)-gap >= 32.
//
//go:noescape
func pairAVX2(s string, gap int, a, b byte) int

// shortAVX2 checks 8..63 candidate positions for 2..32 byte patterns.
// The caller must supply 1 <= gap < len(needle).
//
//go:noescape
func shortAVX2(text, needle string, gap int) int

// Retain the constant-time identity check of Go string equality before
// crossing the assembly ABI. Only compare addresses; never dereference them.
func sameLong(s, p string) bool {
	return unsafe.StringData(s) == unsafe.StringData(p) || equalBlocks(s, p)
}

// equalBlocks compares equal-length strings of at least 256 bytes.
//
//go:noescape
func equalBlocks(s, p string) bool
