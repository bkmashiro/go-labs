package interval

import "sort"

// Merge takes a slice of intervals and returns a minimal slice of non-overlapping
// intervals covering the same points, sorted by Lo.
func Merge[T Ordered](intervals []Interval[T]) []Interval[T] {
	if len(intervals) == 0 {
		return nil
	}

	// Sort by Lo
	sorted := make([]Interval[T], len(intervals))
	copy(sorted, intervals)
	sort.Slice(sorted, func(i, j int) bool {
		return sorted[i].Lo < sorted[j].Lo
	})

	result := []Interval[T]{sorted[0]}
	for _, iv := range sorted[1:] {
		last := &result[len(result)-1]
		// Merge if overlapping or adjacent (shares endpoint)
		if iv.Lo <= last.Hi || iv.Lo == last.Hi {
			if iv.Hi > last.Hi {
				last.Hi = iv.Hi
			}
		} else {
			result = append(result, iv)
		}
	}
	return result
}

// Subtract removes the points in sub from iv, returning 0, 1, or 2 intervals.
func Subtract[T Ordered](iv, sub Interval[T]) []Interval[T] {
	// No overlap — return original
	if !iv.Overlaps(sub) {
		return []Interval[T]{iv}
	}
	// sub fully covers iv — return empty
	if sub.Lo <= iv.Lo && sub.Hi >= iv.Hi {
		return nil
	}

	var result []Interval[T]

	// Left remainder
	if iv.Lo < sub.Lo {
		result = append(result, Interval[T]{Lo: iv.Lo, Hi: sub.Lo})
	}
	// Right remainder
	if iv.Hi > sub.Hi {
		result = append(result, Interval[T]{Lo: sub.Hi, Hi: iv.Hi})
	}
	return result
}

// Cover returns true if the union of intervals covers the target interval completely.
func Cover[T Ordered](intervals []Interval[T], target Interval[T]) bool {
	merged := Merge(intervals)
	for _, iv := range merged {
		if iv.ContainsInterval(target) {
			return true
		}
	}
	// Check if combination of merged intervals covers target
	// After merging, check if any single merged interval covers target,
	// or walk through merged to see if target is fully spanned.
	// Since merged intervals are non-overlapping and sorted, we need to check
	// if there's a contiguous coverage from target.Lo to target.Hi.
	cur := target.Lo
	for _, iv := range merged {
		if iv.Lo > cur {
			// gap before this interval
			return false
		}
		if iv.Hi >= target.Hi {
			return true
		}
		if iv.Hi > cur {
			cur = iv.Hi
		}
	}
	return false
}

// Gaps returns intervals representing the gaps between the given intervals within [lo, hi].
func Gaps[T Ordered](intervals []Interval[T], lo, hi T) []Interval[T] {
	merged := Merge(intervals)

	var gaps []Interval[T]
	cur := lo

	for _, iv := range merged {
		if iv.Lo > hi {
			break
		}
		if iv.Hi < lo {
			continue
		}
		// Clamp to [lo, hi]
		ivLo := iv.Lo
		if ivLo < lo {
			ivLo = lo
		}
		if cur < ivLo {
			gaps = append(gaps, Interval[T]{Lo: cur, Hi: ivLo})
		}
		if iv.Hi > cur {
			cur = iv.Hi
		}
	}

	if cur < hi {
		gaps = append(gaps, Interval[T]{Lo: cur, Hi: hi})
	}

	return gaps
}
