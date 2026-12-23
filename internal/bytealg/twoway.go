package bytealg

// maximalSuffix returns the start and period of a maximal suffix. Reversing
// the byte order (not the input) supplies the other critical-cut candidate.
func maximalSuffix(p string, reverse bool) (start, period int) {
	period = 1
	for j, k := 1, 0; j+k < len(p); {
		a, b := p[start+k], p[j+k]
		switch {
		case a == b:
			k++
			if k == period {
				j += period
				k = 0
			}
		case (a > b) != reverse:
			j += k + 1
			k = 0
			period = j - start
		default:
			start = j
			j++
			k, period = 0, 1
		}
	}
	return start, period
}

// twoWay implements Crochemore–Perrin for a nonempty pattern. The critical
// cut lets a mismatch on the right eliminate a whole range of alignments.
func twoWay(s, p string) int {
	m := len(p)
	if m > len(s) {
		return -1
	}
	cut, shift := maximalSuffix(p, false)
	if k, period := maximalSuffix(p, true); k > cut {
		cut, shift = k, period
	}
	overlap := 0
	if p[:cut] == p[shift:shift+cut] {
		// The right part's period extends across the cut. After shifting,
		// this many leading bytes are already known to match.
		overlap = m - shift
	} else {
		shift = max(cut, m-cut+1)
	}
	for i, known := 0, 0; i <= len(s)-m; {
		j := max(cut, known)
		for j < m && s[i+j] == p[j] {
			j++
		}
		if j < m {
			i += j - cut + 1
			known = 0
			continue
		}
		j = cut
		for j > known && s[i+j-1] == p[j-1] {
			j--
		}
		if j <= known {
			return i
		}
		i += shift
		known = overlap
	}
	return -1
}
