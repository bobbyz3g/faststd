//go:build ignore

// Run from the module root with go run ./docs/benchmarks/report.go.
// The input is the paired, single-CPU Go benchmark output in this directory.
package main

import (
	"cmp"
	"fmt"
	"html"
	"math"
	"os"
	"slices"
	"strconv"
	"strings"
)

var (
	bench  = "docs/benchmarks/"
	assets = "docs/assets/"
)

type series struct {
	suite, name string
	std, fast   []float64
}

func median(values []float64) float64 {
	s := slices.Clone(values)
	slices.Sort(s)
	return (s[(len(s)-1)/2] + s[len(s)/2]) / 2
}

// Divide medians for the main estimate. Divide paired measurements for
// each individual round. These are different statistics.
func (s *series) speedup(round int) float64 {
	if round < 0 {
		return median(s.std) / median(s.fast)
	}
	return s.std[round] / s.fast[round]
}

func (s *series) wins() int {
	n := 0
	for i := range s.std {
		if s.speedup(i) > 1 {
			n++
		}
	}
	return n
}

func save(path, data string) {
	if err := os.WriteFile(path, []byte(data), 0644); err != nil {
		panic(err)
	}
}

func read(file string, want int) []*series {
	data, err := os.ReadFile(bench + file + ".txt")
	if err != nil {
		panic(err)
	}
	byName := map[string]*series{}
	var cases []*series
	round := 0
	for line := range strings.Lines(string(data)) {
		line = strings.TrimSpace(line)
		if line == "PASS" {
			if len(cases) != want {
				panic("incomplete case set")
			}
			round++
			for _, s := range cases {
				if len(s.std) != round || len(s.fast) != round {
					panic("unpaired round for " + s.name)
				}
			}
		}
		if !strings.HasPrefix(line, "Benchmark") {
			continue
		}
		f := strings.Fields(line)
		p := strings.Split(f[0], "/")
		if len(p) != 4 || len(f) != 8 || f[3] != "ns/op" || f[5] != "B/op" || f[7] != "allocs/op" {
			panic("unexpected benchmark format: " + line)
		}
		if f[4] != "0" || f[6] != "0" {
			panic("allocation tie no longer holds: " + line)
		}
		ns, err := strconv.ParseFloat(f[2], 64)
		if err != nil || !(ns > 0) || math.IsInf(ns, 0) {
			panic(line)
		}
		key := strings.Join(p[:3], "/")
		s := byName[key]
		if s == nil {
			s = &series{suite: strings.TrimPrefix(p[0], "Benchmark"), name: p[1] + "/" + p[2]}
			byName[key] = s
			cases = append(cases, s)
		}
		switch p[3] {
		case "Std":
			s.std = append(s.std, ns)
		case "Fast":
			s.fast = append(s.fast, ns)
		default:
			panic(line)
		}
	}
	if round == 0 {
		panic("no complete rounds")
	}
	var csv strings.Builder
	csv.WriteString("suite,case,std_median_ns,faststd_median_ns,speedup,faststd_wins,rounds,std_B_op,faststd_B_op,std_allocs_op,faststd_allocs_op\n")
	for _, s := range cases {
		if len(s.std) != round || len(s.fast) != round {
			panic("truncated round")
		}
		fmt.Fprintf(&csv, "%s,%s,%.4f,%.4f,%.6f,%d,%d,0,0,0,0\n", s.suite, s.name, median(s.std), median(s.fast), s.speedup(-1), s.wins(), round)
	}
	save(bench+file+".csv", csv.String())
	return cases
}

const (
	ink   = "#102b3f"
	muted = "#486174"
	teal  = "#00756a"
	blue  = "#285aa4"
	grid  = "#dbe5ea"
)

type figure struct{ strings.Builder }

func (f *figure) draw(format string, args ...any) { fmt.Fprintf(f, format+"\n", args...) }
func (f *figure) start(h int, title, desc string) {
	f.draw(`<svg xmlns="http://www.w3.org/2000/svg" width="1120" height="%d" viewBox="0 0 1120 %d" role="img" aria-labelledby="title desc">`, h, h)
	f.draw(`<title id="title">%s</title><desc id="desc">%s</desc>`, html.EscapeString(title), html.EscapeString(desc))
	f.draw(`<rect width="1120" height="%d" fill="#ffffff"/><g font-family="Arial, Helvetica, sans-serif">`, h)
	f.text(40, 36, 14, teal, "start", 700, "FASTSTD   /   STRINGS.INDEX")
	f.text(40, 78, 31, ink, "start", 700, title)
	f.text(40, 109, 17, muted, "start", 400, desc)
}
func (f *figure) text(x, y, size int, fill, anchor string, weight int, value string) {
	f.draw(`<text x="%d" y="%d" font-size="%d" fill="%s" text-anchor="%s" font-weight="%d">%s</text>`, x, y, size, fill, anchor, weight, html.EscapeString(value))
}
func (f *figure) line(x, y, u, v int, color string, width int) {
	f.draw(`<path d="M%d %dL%d %d" stroke="%s" stroke-width="%d"/>`, x, y, u, v, color, width)
}
func (f *figure) end(name string) {
	f.draw(`</g></svg>`)
	save(assets+name+".svg", f.String())
}

func slowest(a []*series, round int) *series {
	return slices.MinFunc(a, func(a, b *series) int { return cmp.Compare(a.speedup(round), b.speedup(round)) })
}

func pareto(main, extra []*series) {
	n := len(main[0].std)
	// Both minima must reach 1 to rule out a slowdown in either set.
	lo, hi := 1.0, 1.0
	var points [][2]float64
	fullWins := 0
	for i := -1; i < n; i++ {
		x, y := slowest(main, i).speedup(i), slowest(extra, i).speedup(i)
		if i >= 0 && x > 1 && y > 1 {
			fullWins++
		}
		lo, hi = min(lo, x, y), max(hi, x, y)
		points = append(points, [2]float64{x, y})
	}
	step := math.Max(0.05, math.Ceil((hi-lo)*2)/10)
	lo, hi = math.Floor((lo-0.035)/step)*step, math.Ceil((hi+0.035)/step)*step
	x := func(v float64) int { return 108 + int(math.Round((v-lo)/(hi-lo)*532)) }
	y := func(v float64) int { return 548 - int(math.Round((v-lo)/(hi-lo)*388)) }
	var f figure
	f.start(680, "Pareto test across 53 search workloads", "Each axis shows the smallest speedup in a set. Above 1× on both axes, every case is faster.")
	f.draw(`<rect x="%d" y="160" width="%d" height="%d" fill="#c6f3e4"/>`, x(1), 640-x(1), y(1)-160)
	for i := 0; i <= int(math.Round((hi-lo)/step)); i++ {
		v := lo + float64(i)*step
		t := fmt.Sprintf("%g×", math.Round(v*100)/100)
		f.line(x(v), 160, x(v), 548, grid, 1)
		f.line(108, y(v), 640, y(v), grid, 1)
		f.text(x(v), 573, 15, muted, "middle", 400, t)
		f.text(94, y(v)+5, 15, muted, "end", 400, t)
	}
	f.line(x(1), 160, x(1), 548, muted, 2)
	f.line(108, y(1), 640, y(1), muted, 2)
	f.text(374, 605, 16, ink, "middle", 700, "Original 45  ·  minimum speedup")
	f.draw(`<g transform="translate(36 354) rotate(-90)">`)
	f.text(0, 0, 16, ink, "middle", 700, "Additional 8  ·  minimum speedup")
	f.draw("</g>")
	for i, p := range points[1:] {
		f.draw(`<circle cx="%d" cy="%d" r="6" fill="#ffffff" fill-opacity=".75" stroke="#72899a" stroke-width="2"><title>Round %d: %.3f×, %.3f×</title></circle>`, x(p[0]), y(p[1]), i+1, p[0], p[1])
	}
	f.draw(`<rect x="%d" y="%d" width="14" height="14" fill="%s" stroke="white" stroke-width="2"/>`, x(1)-7, y(1)-7, ink)
	f.draw(`<path d="M%d %d l12 12 -12 12 -12 -12Z" fill="%s" stroke="white" stroke-width="2"/>`, x(points[0][0]), y(points[0][1])-12, teal)
	f.line(685, 150, 685, 596, grid, 1)
	wins, total, logs := 0, 0, 0.0
	for _, group := range [][]*series{main, extra} {
		for _, s := range group {
			total++
			if s.speedup(-1) > 1 {
				wins++
			}
			logs += math.Log(s.speedup(-1))
		}
	}
	f.text(725, 178, 15, muted, "start", 700, "FASTER MEDIANS")
	f.text(725, 237, 48, ink, "start", 700, fmt.Sprintf("%d / %d", wins, total))
	f.text(725, 270, 19, teal, "start", 700, fmt.Sprintf("%.2f× geometric mean", math.Exp(logs/float64(total))))
	f.line(725, 300, 1074, 300, grid, 1)
	f.text(725, 337, 15, muted, "start", 700, "SMALLEST SPEEDUPS")
	for i, g := range [][]*series{main, extra} {
		s := slowest(g, -1)
		f.text(725, 379+i*39, 19, ink, "start", 400, s.name)
		f.text(1074, 379+i*39, 20, teal, "end", 700, fmt.Sprintf("%.3f×", s.speedup(-1)))
	}
	f.line(725, 450, 1074, 450, grid, 1)
	f.text(725, 484, 15, muted, "start", 700, "ALL 53 FASTER IN THE SAME ROUND")
	f.text(725, 532, 34, ink, "start", 700, fmt.Sprintf("%d / %d rounds", fullWins, n))
	f.text(725, 574, 16, muted, "start", 400, "Both implementations: 0 allocs/op")
	f.draw(`<path d="M53 637 l9 9 -9 9 -9 -9Z" fill="%s"/><rect x="323" y="640" width="12" height="12" fill="%s"/><circle cx="540" cy="646" r="6" fill="white" stroke="#72899a" stroke-width="2"/>`, teal, ink)
	f.text(72, 652, 16, ink, "start", 400, "faststd, ratios of medians")
	f.text(346, 652, 16, ink, "start", 400, "Go strings.Index")
	f.text(558, 652, 16, ink, "start", 400, "Individual round")
	f.draw(`<rect x="768" y="637" width="18" height="18" fill="#c6f3e4"/>`)
	f.text(799, 652, 16, ink, "start", 400, "Both sets above 1×")
	f.end("pareto")
}

func detail(main, extra []*series) {
	var f figure
	f.start(2000, "Speedup by workload", "Go strings.Index ÷ faststd/strings.Index   /   Log scale   /   Dots show ratios of medians. Lines span paired rounds.")
	lo, hi := -1.0, 1.0
	for _, g := range [][]*series{main, extra} {
		for _, s := range g {
			for i := range s.std {
				v := math.Log2(s.speedup(i))
				lo, hi = min(lo, math.Floor(v)), max(hi, math.Ceil(v))
			}
		}
	}
	x := func(v float64) int { return 316 + int(math.Round(540*(math.Log2(v)-lo)/(hi-lo))) }
	y := 138
	for k, g := range [][]*series{main, extra} {
		color := []string{teal, blue}[k]
		title := []string{"ORIGINAL 45", "ADDITIONAL 8"}[k]
		f.draw(`<rect x="28" y="%d" width="1064" height="36" rx="4" fill="#eff4f7"/>`, y)
		f.text(40, y+24, 15, color, "start", 700, title)
		f.text(960, y+24, 14, muted, "end", 700, "SPEEDUP")
		f.text(1078, y+24, 14, muted, "end", 700, "WINS")
		for i := lo; i <= hi; i++ {
			v := math.Exp2(i)
			width, c := 1, grid
			if v == 1 {
				width, c = 2, ink
			}
			f.text(x(v), y+24, 13, muted, "middle", 400, fmt.Sprintf("%g×", v))
			f.line(x(v), y+36, x(v), y+36+len(g)*32, c, width)
		}
		y += 57
		slices.SortStableFunc(g, func(a, b *series) int { return cmp.Compare(a.speedup(-1), b.speedup(-1)) })
		for _, s := range g {
			low, high := s.speedup(0), s.speedup(0)
			for i := range s.std {
				v := s.speedup(i)
				low, high = min(low, v), max(high, v)
			}
			f.text(40, y, 16, ink, "start", 400, s.name)
			f.line(x(low), y-5, x(high), y-5, "#9db1bf", 4)
			f.draw(`<circle cx="%d" cy="%d" r="6" fill="%s" stroke="white" stroke-width="1.25"/>`, x(s.speedup(-1)), y-5, color)
			f.text(960, y, 16, color, "end", 700, fmt.Sprintf("%.3f×", s.speedup(-1)))
			f.text(1078, y, 16, ink, "end", 400, fmt.Sprintf("%d / %d", s.wins(), len(s.std)))
			y += 32
		}
		y += 6
	}
	f.text(40, y+8, 15, muted, "start", 400, "A win means a lower ns/op in that round. Each range extends from the smallest to the largest paired speedup.")
	f.end("workloads")
}

func main() {
	if len(os.Args) > 2 {
		panic("usage: go run ./docs/benchmarks/report.go [results-directory]")
	}
	if len(os.Args) == 2 {
		bench = os.Args[1] + "/"
		assets = bench
	}
	var main, extra []*series
	for _, s := range read("bench", 53) {
		if s.suite == "Extra" {
			extra = append(extra, s)
		} else {
			main = append(main, s)
		}
	}
	if len(extra) != 8 {
		panic("expected 8 additional workloads")
	}
	read("confirm", 6)
	pareto(main, extra)
	detail(main, extra)
}
