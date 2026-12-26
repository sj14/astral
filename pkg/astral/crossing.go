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
	for lo.Before(span.End) {
		// Near a grazing transit both crossings can occur in a short interval.
		step := 5 * time.Minute
		if h > -0.1 && h < 0.1 {
			step = 30 * time.Second
		}
		hi := lo.Add(step)
		if hi.After(span.End) {
			hi = span.End
		}
		next := height(hi)
		if (direction == Rising && h <= 0 && next > 0) ||
			(direction == Setting && h >= 0 && next < 0) {
			// Use a common millisecond grid so overlapping periods share
			// identical endpoints even when their search windows differ.
			n := sort.Search(int(hi.Sub(lo)/time.Millisecond), func(i int) bool {
				h := height(lo.Add(time.Duration(i+1) * time.Millisecond))
				if direction == Rising {
					return h > 0
				}
				return h < 0
			})
			return lo.Add(time.Duration(n) * time.Millisecond), nil
		}
		above = above && next > 0
		below = below && next < 0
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
