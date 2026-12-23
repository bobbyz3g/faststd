//go:build ignore

// Run from the module root with go run ./docs/frontier/plot.go [run-directory].
package main

import (
	"cmp"
	"encoding/csv"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

const defaultID = "P32-B4-T63"

type point struct {
	id     string
	ns, gb float64
}

type result struct {
	point
	short, long []float64
	frontier    bool
	hits        int
}

func check(err error) {
	if err != nil {
		panic(err)
	}
}

func number(raw string) float64 {
	v, err := strconv.ParseFloat(raw, 64)
	check(err)
	if !(v > 0) || math.IsInf(v, 0) {
		panic("invalid measurement: " + raw)
	}
	return v
}

func integer(raw string) int {
	n, err := strconv.Atoi(raw)
	check(err)
	if n < 1 {
		panic("invalid count: " + raw)
	}
	return n
}

func load(path string, configs []string) ([]*result, int) {
	f, err := os.Open(path)
	check(err)
	defer f.Close()
	rows, err := csv.NewReader(f).ReadAll()
	check(err)
	if len(rows) < 2 || strings.Join(rows[0], ",") != "round,slot,config,first,short_batches,short_ns_batch,long_batches,long_ns_batch" {
		panic("unexpected input")
	}
	rounds := (len(rows) - 1) / len(configs)
	if rounds == 0 || (len(rows)-1)%len(configs) != 0 {
		panic("incomplete round")
	}
	byID := map[string]*result{}
	var all []*result
	for _, id := range configs {
		r := &result{point: point{id: id}, short: make([]float64, rounds), long: make([]float64, rounds)}
		byID[id] = r
		all = append(all, r)
	}
	for i, row := range rows[1:] {
		k := i / len(configs)
		if integer(row[0]) != k+1 || integer(row[1]) != i%len(configs)+1 || row[3] != []string{"Short", "Long"}[k%2] {
			panic("round, slot or order mismatch")
		}
		r := byID[row[2]]
		if r == nil || r.short[k] != 0 {
			panic("unknown or duplicated configuration: " + row[2])
		}
		integer(row[4])
		integer(row[6])
		// The runner measures 32 complete queries per batch. One byte/ns
		// equals one decimal GB/s. All long queries cover the full input.
		r.short[k] = number(row[5]) / 32
		r.long[k] = (32 * 65536) / number(row[7])
	}
	return all, rounds
}

func median(sorted []float64) float64 {
	return (sorted[(len(sorted)-1)/2] + sorted[len(sorted)/2]) / 2
}

// An exact tie in both coordinates does not dominate either point.
func efficient(p point, set []point) bool {
	for _, q := range set {
		if q.ns <= p.ns && q.gb >= p.gb && (q.ns < p.ns || q.gb > p.gb) {
			return false
		}
	}
	return true
}

func summarize(all []*result, rounds int) []point {
	var set, front []point
	for k := range rounds {
		set = set[:0]
		for _, r := range all {
			set = append(set, point{r.id, r.short[k], r.long[k]})
		}
		for i, p := range set {
			if efficient(p, set) {
				all[i].hits++
			}
		}
	}
	set = set[:0]
	for _, r := range all {
		slices.Sort(r.short)
		slices.Sort(r.long)
		r.ns = median(r.short)
		r.gb = median(r.long)
		set = append(set, r.point)
	}
	for _, r := range all {
		r.frontier = efficient(r.point, set)
		if r.frontier {
			front = append(front, r.point)
		}
	}
	slices.SortFunc(front, func(a, b point) int { return cmp.Compare(a.ns, b.ns) })
	return front
}

func saveTable(path string, all []*result, rounds int) {
	var csv strings.Builder
	csv.WriteString("config,short_ns,long_GB_s,frontier,rounds_on_frontier,rounds,short_q1_ns,short_q3_ns,long_q1_GB_s,long_q3_GB_s\n")
	a, b := rounds/4, rounds-1-rounds/4
	for _, r := range all {
		fmt.Fprintf(&csv, "%s,%.6f,%.6f,%t,%d,%d,%.6f,%.6f,%.6f,%.6f\n",
			r.id, r.ns, r.gb, r.frontier, r.hits, rounds, r.short[a], r.short[b], r.long[a], r.long[b])
	}
	check(os.WriteFile(path, []byte(csv.String()), 0644))
}

func main() {
	dir, asset := "docs/frontier", "docs/assets/frontier.svg"
	if len(os.Args) > 2 {
		panic("usage: go run ./docs/frontier/plot.go [run-directory]")
	}
	if len(os.Args) == 2 {
		dir = os.Args[1]
		asset = filepath.Join(dir, "frontier.svg")
	}
	configs := []string{"Std"}
	for _, p := range []int{32, 64, 128, 256} {
		for _, b := range []int{1, 2, 4, 8} {
			for _, t := range []int{15, 31, 63, 127} {
				configs = append(configs, fmt.Sprintf("P%d-B%d-T%d", p, b, t))
			}
		}
	}
	all, rounds := load(filepath.Join(dir, "rounds.csv"), configs)
	front := summarize(all, rounds)
	saveTable(filepath.Join(dir, "summary.csv"), all, rounds)
	draw(asset, all, front, rounds)
	retest, n := load(filepath.Join(dir, "confirm.csv"), []string{"Std", defaultID, "P64-B1-T63", "P64-B2-T63"})
	summarize(retest, n)
	saveTable(filepath.Join(dir, "confirm-summary.csv"), retest, n)
}

const (
	ink    = "#181b1b"
	muted  = "#606767"
	green  = "#008765"
	purple = "#6154c9"
)

type svg struct{ strings.Builder }

func (s *svg) add(format string, args ...any) { fmt.Fprintf(s, format+"\n", args...) }
func (s *svg) label(x, y float64, size int, weight int, color, align, value string) {
	s.add(`<text x="%.2f" y="%.2f" font-size="%d" font-weight="%d" fill="%s" text-anchor="%s">%s</text>`, x, y, size, weight, color, align, value)
}

func (s *svg) marker(x, y float64, id string, on bool) {
	switch {
	case id == "Std":
		s.add(`<rect x="%.2f" y="%.2f" width="15" height="15" rx="2" fill="%s" stroke="white" stroke-width="2"/>`, x-7.5, y-7.5, ink)
	case id == defaultID:
		s.add(`<path d="M%.2f %.2f l11 11 -11 11 -11 -11Z" fill="%s" stroke="white" stroke-width="2"/>`, x, y-11, purple)
	case on:
		s.add(`<circle cx="%.2f" cy="%.2f" r="7" fill="%s" stroke="white" stroke-width="2"/>`, x, y, green)
	default:
		s.add(`<circle cx="%.2f" cy="%.2f" r="5" fill="#b2bcbd" stroke="white" stroke-width="1.2"/>`, x, y)
	}
}

// Round the range outwards so the two panels can use different tick spacing.
type axis struct{ lo, hi, step float64 }

func scale(minimum, maximum float64) axis {
	pad := max((maximum-minimum)*0.12, maximum*0.003)
	a, b := max(0, minimum-pad), maximum+pad
	step := math.Pow(10, math.Floor(math.Log10((b-a)/5)))
	for _, m := range []float64{1, 2, 2.5, 5, 10} {
		if (b-a)/(step*m) <= 6.5 {
			step *= m
			break
		}
	}
	return axis{math.Floor(a/step) * step, math.Ceil(b/step) * step, step}
}

func (a axis) ticks(fn func(float64, string)) {
	for i := 0; i <= int(math.Round((a.hi-a.lo)/a.step)); i++ {
		v := a.lo + float64(i)*a.step
		fn(v, fmt.Sprintf("%g", math.Round(v*1e6)/1e6))
	}
}

func (s *svg) panel(left float64, detail bool, all []*result, front []point) {
	const w, h, top = 465., 335., 172.
	title := "All configurations"
	xmin, xmax := front[0].ns, front[len(front)-1].ns
	ymin, ymax := front[0].gb, front[len(front)-1].gb
	if detail {
		title = "Pareto frontier  ·  detail"
	} else {
		for _, r := range all {
			xmin, xmax = min(xmin, r.ns), max(xmax, r.ns)
			ymin, ymax = min(ymin, r.gb), max(ymax, r.gb)
		}
	}
	ax, ay := scale(xmin, xmax), scale(ymin, ymax)
	x := func(v float64) float64 { return left + w*(v-ax.lo)/(ax.hi-ax.lo) }
	y := func(v float64) float64 { return top + h - h*(v-ay.lo)/(ay.hi-ay.lo) }
	s.label(left, 140, 21, 600, ink, "start", title)
	s.add(`<g transform="translate(%.0f 340) rotate(-90)">`, left-57)
	s.label(0, 0, 17, 400, ink, "middle", "64 KiB throughput (GB/s)")
	s.add("</g>")
	s.label(left+w/2, 570, 17, 400, ink, "middle", "Short-text latency (ns/query)")
	ay.ticks(func(v float64, tick string) {
		s.add(`<path d="M%.2f %.2f h465" stroke="#e2e6e6"/>`, left, y(v))
		s.label(left-13, y(v)+5, 15, 400, muted, "end", tick)
	})
	ax.ticks(func(v float64, tick string) {
		s.add(`<path d="M%.2f 507 v5" stroke="#b3baba"/>`, x(v))
		s.label(x(v), 535, 15, 400, muted, "middle", tick)
	})
	s.add(`<path d="M%.2f 172 v335 h465" fill="none" stroke="#b3baba"/>`, left)
	inside := func(p point) bool { return p.ns >= ax.lo && p.ns <= ax.hi && p.gb >= ay.lo && p.gb <= ay.hi }
	for _, r := range all {
		if !r.frontier && r.id != "Std" && r.id != defaultID && inside(r.point) {
			s.add(`<g><title>%s · %.3f ns · %.3f GB/s</title>`, r.id, r.ns, r.gb)
			s.marker(x(r.ns), y(r.gb), r.id, false)
			s.add("</g>")
		}
	}
	if len(front) > 1 {
		var coords strings.Builder
		for _, p := range front {
			fmt.Fprintf(&coords, "%.2f,%.2f ", x(p.ns), y(p.gb))
		}
		s.add(`<polyline fill="none" stroke="%s" stroke-width="3.5" stroke-linejoin="round" points="%s"/>`, green, coords.String())
	}
	for _, r := range all {
		if (r.frontier || r.id == "Std" || r.id == defaultID) && inside(r.point) {
			s.add(`<g><title>%s · %.3f ns · %.3f GB/s</title>`, r.id, r.ns, r.gb)
			s.marker(x(r.ns), y(r.gb), r.id, r.frontier)
			s.add("</g>")
		}
	}
	// A rising frontier leaves room below points on the left and above
	// points on the right. Keep the labels clear of the connecting line.
	labels := front
	if !detail {
		labels = []point{all[0].point} // Go standard library
	}
	for i, p := range labels {
		if len(labels) > 4 && i != 0 && i != len(labels)-1 {
			continue
		}
		anchor, dx, dy := "start", 18., 22.
		if x(p.ns) > left+w/2 {
			anchor, dx, dy = "end", -18., -36.
		}
		if y(p.gb) > top+h-55 || !detail {
			dy = -6
		}
		if y(p.gb) < top+48 {
			dy = 22
		}
		name, color := p.id, green
		switch p.id {
		case defaultID:
			name, color = "faststd default", purple
		case "Std":
			name, color = "Go strings.Index", ink
		}
		s.label(x(p.ns)+dx, y(p.gb)+dy, 16, 600, color, anchor, name)
		s.label(x(p.ns)+dx, y(p.gb)+dy+21, 15, 400, muted, anchor, fmt.Sprintf("%.2f ns · %.2f GB/s", p.ns, p.gb))
	}
}

func draw(path string, all []*result, front []point, rounds int) {
	var s svg
	s.add(`<svg xmlns="http://www.w3.org/2000/svg" width="1180" height="666" viewBox="0 0 1180 666" role="img" aria-labelledby="title desc">`)
	s.add(`<title id="title">faststd strings.Index · empirical Pareto frontier</title>`)
	s.add(`<desc id="desc">Short-text latency decreases to the left. Long-text throughput increases upwards. %d of %d configurations are non-dominated on the two medians. The second panel enlarges this region.</desc>`, len(front), len(all))
	s.add(`<rect width="1180" height="666" fill="white"/><g font-family="Arial, Helvetica, sans-serif">`)
	s.label(39, 52, 33, 600, ink, "start", "String search latency vs. throughput")
	s.label(1140, 50, 19, 600, muted, "end", "faststd / strings.Index")
	s.label(40, 87, 18, 400, muted, "start", fmt.Sprintf("64 parameter settings and Go strings.Index   ·   %d-round medians   ·   Faster toward the upper left", rounds))
	s.panel(89, false, all, front)
	s.panel(667, true, all, front)
	s.add(`<path d="M84 624 h46" stroke="%s" stroke-width="3.5"/>`, green)
	s.marker(107, 624, "", true)
	s.label(145, 630, 17, 400, ink, "start", "Measured frontier")
	s.marker(365, 624, "", false)
	s.label(385, 630, 17, 400, ink, "start", "Other configurations")
	s.marker(669, 624, defaultID, false)
	s.label(690, 630, 17, 400, ink, "start", "faststd default")
	s.marker(927, 624, "Std", false)
	s.label(946, 630, 17, 400, ink, "start", "Go strings.Index")
	s.add("</g></svg>")
	check(os.WriteFile(path, []byte(s.String()), 0644))
}
