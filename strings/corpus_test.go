package strings_test

import (
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	faststrings "github.com/bobbyz3g/faststd/strings"
)

// Use the installed Go source tree so the package ships no third-party data.
// All inputs are built before timing. A mutation need not make a query miss.
func sourceQueries(t testing.TB, n int) [256]workload {
	t.Helper()
	var src strings.Builder
	for _, file := range []string{"strings/strings.go", "net/http/server.go", "encoding/json/encode.go"} {
		data, err := os.ReadFile(filepath.Join(runtime.GOROOT(), "src", file))
		if err != nil {
			t.Skipf("requires local Go sources: %v", err)
		}
		src.Write(data)
	}
	s := src.String()
	if len(s) < n {
		t.Skip("source corpus too small")
	}
	r := rand.New(rand.NewPCG(812, uint64(n)))
	var queries [256]workload
	for i := range queries {
		offset := r.IntN(len(s) - n + 1)
		text := s[offset : offset+n]
		m := min(n/2, []int{2, 3, 5, 8, 12, 24, 64, 128}[i%8])
		j := r.IntN(n - m + 1)
		p := []byte(text[j : j+m])
		if i%16 >= 8 {
			p[m/2] ^= 1
		}
		queries[i] = workload{text: text, needle: string(p)}
	}
	return queries
}

func TestSourceQueries(t *testing.T) {
	for _, n := range []int{48, 256, 4096, 65536} {
		hits := 0
		for _, q := range sourceQueries(t, n) {
			check(t, q.text, q.needle)
			if strings.Contains(q.text, q.needle) {
				hits++
			}
		}
		t.Logf("n=%d, hits=%d/256", n, hits)
	}
}

func BenchmarkCorpus(b *testing.B) {
	for _, n := range []int{48, 256, 4096, 65536} {
		queries := sourceQueries(b, n)
		b.Run(fmt.Sprintf("Source/%dB", n), func(b *testing.B) {
			compare(b, func(b *testing.B) {
				i := 0
				for b.Loop() {
					q := &queries[i&255]
					strings.Index(q.text, q.needle)
					i++
				}
			}, func(b *testing.B) {
				i := 0
				for b.Loop() {
					q := &queries[i&255]
					faststrings.Index(q.text, q.needle)
					i++
				}
			})
		})
	}
}
