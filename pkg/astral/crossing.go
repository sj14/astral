package astral

import (
	"errors"
	"sort"
	"time"
)

// sameCalendarDay reports whether t falls on the same calendar day as date,
// in date's location.
func sameCalendarDay(t, date time.Time) bool {
	ty, tm, td := t.In(date.Location()).Date()
	dy, dm, dd := date.Date()
	return ty == dy && tm == dm && td == dd
}

// localDay finds the first and last boundaries of the date containing at.
// Search from a known instant on that date: local midnight can be skipped
// or repeated, and time.Date may normalize it onto the preceding date.
func localDay(at time.Time) Interval {
	at = at.Truncate(time.Second)
	const seconds = 48 * 60 * 60
	before := sort.Search(seconds, func(i int) bool {
		return !sameCalendarDay(at.Add(-time.Duration(i)*time.Second), at)
	})
	after := sort.Search(seconds, func(i int) bool {
		return !sameCalendarDay(at.Add(time.Duration(i)*time.Second), at)
	})
	return Interval{
		Start: at.Add(-time.Duration(before-1) * time.Second),
		End:   at.Add(time.Duration(after) * time.Second),
	}
}

var (
	errAboveTarget = errors.New("above target elevation")
	errBelowTarget = errors.New("below target elevation")
)

// findCrossing returns the first crossing in [Start, End). If only the
// opposite crossing occurs, neither all-day condition applies.
func findCrossing(span Interval, direction Direction, height func(time.Time) float64) (time.Time, error) {
	lo := span.Start
	h := height(lo)
	above, below := h > 0, h < 0
	const step = 15 * time.Minute
	prev, previous := lo, h
	for {
		hi := lo.Add(step)
		if hi.After(span.End) {
			hi = span.End
		}
		next := h
		if hi.After(lo) {
			next = height(hi)
		}
		// A peak or trough can hide two crossings between samples.
		// Include one-sided extrema at both ends of the search window.
		peak := h <= 0 && h >= previous && h >= next
		trough := h >= 0 && h <= previous && h <= next
		if (peak || trough) && (h != previous || h != next) {
			if at, ok := hiddenCrossing(prev, hi, direction, peak, height); ok {
				return at, nil
			}
		}
		if !lo.Before(span.End) {
			break
		}
		if (direction == Rising && h <= 0 && next > 0) ||
			(direction == Setting && h >= 0 && next < 0) {
			return refineCrossing(lo, hi, direction, height), nil
		}
		above = above && next > 0
		below = below && next < 0
		prev, previous = lo, h
		lo, h = hi, next
	}
	if above {
		return time.Time{}, errAboveTarget
	}
	if below {
		return time.Time{}, errBelowTarget
	}
	return time.Time{}, ErrNoEvent
}

// Search a unimodal interval for a sample on the opposite side of zero.
// Stop as soon as the two crossings are bracketed.
func hiddenCrossing(start, end time.Time, direction Direction, peak bool, height func(time.Time) float64) (time.Time, bool) {
	lo, hi := start, end
	for hi.Sub(lo) >= 2*time.Millisecond {
		mid := lo.Add((hi.Sub(lo) / 2).Truncate(time.Millisecond))
		h := height(mid)
		if (peak && h > 0) || (!peak && h < 0) {
			if (direction == Rising) == peak {
				return refineCrossing(start, mid, direction, height), true
			}
			return refineCrossing(mid, end, direction, height), true
		}
		if (height(mid.Add(time.Millisecond)) > h) == peak {
			lo = mid
		} else {
			hi = mid
		}
	}
	return time.Time{}, false
}

// Use a common millisecond grid so overlapping periods share endpoints.
func refineCrossing(lo, hi time.Time, direction Direction, height func(time.Time) float64) time.Time {
	n := sort.Search(int(hi.Sub(lo)/time.Millisecond), func(i int) bool {
		h := height(lo.Add(time.Duration(i+1) * time.Millisecond))
		if direction == Rising {
			return h > 0
		}
		return h < 0
	})
	return lo.Add(time.Duration(n) * time.Millisecond)
}
