//go:build frontier

package strings_test

import (
	"fmt"
	"strings"
	"testing"

	faststrings "github.com/bobbyz3g/faststd/strings"
)

const scanBytes = 64 << 10

// Each mix cycles through exactly 32 queries. Generate once, outside timing.
// Do not count unsearched suffixes as throughput on early hits.
func frontierInputs(t testing.TB) (short, long []workload) {
	t.Helper()
	window := 0
	for _, q := range append(workloads(), extraCases()...) {
		if strings.HasPrefix(q.name, "Short/") {
			short = append(short, q)
		}
		if len(q.text) != scanBytes || strings.HasPrefix(q.name, "Early/") || q.name == "Text/Middle" || q.name == "Dense/Late" {
			continue
		}
		long = append(long, q)
		switch q.name {
		case "Text/LogMiss", "Text/LogLate", "Text/JSON", "Text/UTF8", "Text/English", "Text/AbsentFirst",
			"Binary/Miss", "Binary/Late", "Binary/SmallAlphabet", "Dense/Similar", "Dense/Pair", "Dense/Alternating",
			"Periodic/Step2", "Periodic/Step4", "Periodic/Step8", "Periodic/Step16":
			n := max(2*len(q.needle), []int{96, 128, 192, 256}[window%4])
			window++
			short = append(short, workload{q.name, q.text[len(q.text)-n:], q.needle})
		}
	}
	short = append(short, workload{"Short/Unicode", "今天上午服务正常，正在执行查询。", "服务"})
	// Interrupted zero padding produces many plausible candidate offsets.
	padded := func(n int) []workload {
		var out []workload
		for _, m := range []int{16, 32, 64, 128} {
			p := strings.Repeat("\x00", m)
			s := strings.Repeat(p[:m-1]+"\x01", n/m)
			out = append(out, workload{fmt.Sprintf("Padding/Miss%d", m), s, p},
				workload{fmt.Sprintf("Padding/Tail%d", m), s[:n-m] + p, p})
		}
		return out
	}
	short = append(short, padded(256)...)
	long = append(long, padded(scanBytes)...)
	if len(short) != 32 || len(long) != 32 {
		t.Fatalf("mix sizes: %d, %d", len(short), len(long))
	}
	return short, long
}

func TestFrontierInputs(t *testing.T) {
	short, long := frontierInputs(t)
	for _, q := range short {
		if len(q.text) > 256 {
			t.Fatalf("%s: too long", q.name)
		}
		check(t, q.text, q.needle)
	}
	for _, q := range long {
		i := strings.Index(q.text, q.needle)
		if len(q.text) != scanBytes || (i != -1 && i+len(q.needle) != scanBytes) {
			t.Fatalf("%s: expected a full scan, got length %d and index %d", q.name, len(q.text), i)
		}
		check(t, q.text, q.needle)
	}
}

func BenchmarkFrontier(b *testing.B) {
	short, long := frontierInputs(b)
	for _, impl := range []string{"Fast", "Std"} {
		b.Run(impl, func(b *testing.B) {
			run := func(name string, queries []workload) {
				b.Run(name, func(b *testing.B) {
					// Time complete batches so every query has the same weight.
					if impl == "Std" {
						for b.Loop() {
							for i := range queries {
								q := &queries[i]
								strings.Index(q.text, q.needle)
							}
						}
						return
					}
					for b.Loop() {
						for i := range queries {
							q := &queries[i]
							faststrings.Index(q.text, q.needle)
						}
					}
				})
			}
			if *reverse {
				run("Long", long)
				run("Short", short)
			} else {
				run("Short", short)
				run("Long", long)
			}
		})
	}
}
