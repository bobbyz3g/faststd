//go:build !amd64 || purego

package bytealg

const hasAVX2 = false

func pairAVX2(s string, gap int, a, b byte) int {
	panic("bytealg: AVX2 unavailable")
}

func shortAVX2(text, needle string, gap int) int {
	panic("bytealg: AVX2 unavailable")
}

func sameLong(s, p string) bool { return s == p }
