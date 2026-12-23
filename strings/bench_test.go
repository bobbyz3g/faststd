package strings_test

import (
	"flag"
	"fmt"
	"math/rand/v2"
	"strings"
	"testing"

	faststrings "github.com/bobbyz3g/faststd/strings"
)

type workload struct {
	name, text, needle string
}

func workloads() []workload {
	const n = 64 << 10
	fill := func(row string) string { return strings.Repeat(row, n/len(row)+1)[:n] }
	tail := func(s, p string) string { return s[:len(s)-len(p)] + p }
	log := fill("2026-02-12T09:25:11Z INFO worker=17 request=5cf40d method=GET path=/items status=200 duration=34ms\n")
	js := fill("{\"request_id\":12345,\"user\":\"Morgan\",\"action\":\"subscribe\",\"created_at\":1700000000}\n")
	chinese := fill("今天上午服务正常，正在执行字符串查找性能测试。任务已完成，等待下一次请求。")
	ascii := fill("The quick brown fox jumps over the lazy dog. A quick check of the text will help. ")
	r := rand.New(rand.NewPCG(42, 77))
	random := func(size, alphabet int) string {
		b := make([]byte, size)
		for i := range b {
			b[i] = byte(r.IntN(alphabet))
		}
		return string(b)
	}
	bin := random(n, 256)
	dna := random(n, 4)
	long := strings.Repeat("abcde", 25) + "xyz"
	dense := strings.Repeat("a", n)
	period := strings.Repeat("abc", 1024)
	large := random(1<<20, 256)
	cases := []workload{
		{"Short/URL", "https://example.org/api/v2/index?q=go", "/v2/"},
		{"Short/Miss", "GET /users/42 HTTP/1.1", "admin"},
		{"Short/96B", log[:96], "status=5"},
		{"Early/First", log, "2026-02-12"},
		{"Early/Within32", log, "INFO"},
		{"Early/Byte", log, "Z"},
		{"Text/LogMiss", log, "status=503"},
		{"Text/LogLate", tail(log, "request=timeout"), "request=timeout"},
		{"Text/JSON", js, "\"transaction_id\""},
		{"Text/UTF8", tail(chinese, "字符串查找失败"), "字符串查找失败"},
		{"Text/English", ascii, "theory"},
		{"Text/AbsentFirst", ascii, "#error"},
		{"Text/Middle", log[:n/2] + "WARN" + log[n/2+4:], "WARN"},
		{"Binary/Miss", bin, "\xff\x00\xfe\x00\x01\xff"},
		{"Binary/Late", tail(bin, long), long},
		{"Binary/SmallAlphabet", dna, random(24, 4)},
		{"Binary/1MiB", large, random(32, 256)},
		{"Dense/LastDiff", dense, strings.Repeat("a", 127) + "b"},
		{"Dense/InnerDiff", dense, strings.Repeat("a", 63) + "b" + strings.Repeat("a", 64)},
		{"Dense/Similar", fill("id=00001;"), "id=00002;"},
		{"Dense/Pair", fill("axba"), "ayba"},
		{"Dense/Alternating", fill("axbaayxa"), "ayba"},
		{"Dense/LongPeriodic", fill("abcacb"), strings.Repeat("abc", 48)},
		{"Dense/LongLate", tail(fill("abcacb"), strings.Repeat("abc", 48)), strings.Repeat("abc", 48)},
		{"Dense/NearMiss", fill(strings.Repeat("a", 255) + "b"), strings.Repeat("a", 256)},
		{"Binary/LongSmallAlphabet", dna, random(256, 4)},
		{"Dense/Overlap", period + "!" + period, period + "abc"},
		{"Long/4KiB", large, random(4096, 256)},
		{"Long/512B", large, random(512, 256)},
		{"Long/Late", tail(large, period), period},
		{"Long/Early", large, large[8:1032]},
		{"Long/EarlyShared", large[:1] + large, large[:1024]},
		{"Long/ASCII", strings.Repeat(log, 16), strings.Repeat("request_id", 100)},
		{"Long/Periodic", strings.Repeat(dense, 16), strings.Repeat("a", 1023) + "b"},
		{"Long/Saturated", strings.Repeat(dna, 16), random(1024, 4)},
	}
	for _, step := range []int{2, 4, 8, 16, 32, 64} {
		cases = append(cases, workload{fmt.Sprintf("Periodic/Step%d", step), fill("a" + strings.Repeat(" ", step-1)), "aa"})
	}
	return cases
}

func TestWorkloads(t *testing.T) {
	for _, tc := range workloads() {
		t.Run(tc.name, func(t *testing.T) { check(t, tc.text, tc.needle) })
	}
}

func BenchmarkIndex(b *testing.B) {
	benchmarkWorkloads(b, workloads())
}

// Additional probes are reported separately from the original 45 cases.
func extraCases() []workload {
	p := strings.Repeat("abcd", 256)
	s := strings.Repeat("?", 64<<10)
	return []workload{
		{"Short/Dense", strings.Repeat("a", 64), "aaabaaaa"},
		{"Short/Last", strings.Repeat("x", 48) + "0123456789abcdef", "0123456789abcdef"},
		{"Short/ManyStarts", strings.Repeat("abc", 21), "axca"},
		{"Short/Small", "abcdabcdabcd", "abcde"},
		{"Long/Copy", strings.Clone(p) + s, p},
		{"Long/Prefix", "a" + p + s, p},
		{"Long/Miss", "aa" + strings.Repeat("abc", 32768), p},
		{"Dense/Late", strings.Repeat("axbaayxa", 8192) + "ayba", "ayba"},
	}
}

func TestExtra(t *testing.T) {
	for _, tc := range extraCases() {
		t.Run(tc.name, func(t *testing.T) { check(t, tc.text, tc.needle) })
	}
}

func BenchmarkExtra(b *testing.B) {
	benchmarkWorkloads(b, extraCases())
}

func benchmarkWorkloads(b *testing.B, cases []workload) {
	for _, tc := range cases {
		b.Run(tc.name, func(b *testing.B) {
			s, p := tc.text, tc.needle
			compare(b, func(b *testing.B) {
				for b.Loop() {
					strings.Index(s, p)
				}
			}, func(b *testing.B) {
				for b.Loop() {
					faststrings.Index(s, p)
				}
			})
		})
	}
}

var reverse = flag.Bool("reverse", false, "benchmark faststd first")

// Alternate measurement order between processes, outside the timed loops.
func compare(b *testing.B, std, fast func(*testing.B)) {
	if *reverse {
		b.Run("Fast", fast)
		b.Run("Std", std)
		return
	}
	b.Run("Std", std)
	b.Run("Fast", fast)
}
