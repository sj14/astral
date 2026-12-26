package astral

import (
	"testing"
	"time"
)

func TestBriefCrossings(t *testing.T) {
	start := time.Unix(0, 0)
	span := Interval{Start: start, End: start.Add(time.Hour)}
	for _, seconds := range []int{20, 1300, 3580} {
		center := start.Add(time.Duration(seconds) * time.Second)
		for _, sign := range []float64{-1, 1} {
			height := func(at time.Time) float64 {
				x := at.Sub(center).Seconds()
				return sign * (1 - x*x/100)
			}
			for _, direction := range []Direction{Rising, Setting} {
				want := center.Add(10 * time.Second)
				if (direction == Rising) == (sign > 0) {
					want = center.Add(-10 * time.Second)
				}
				got, err := findCrossing(span, direction, height)
				if err != nil || !got.Equal(want) {
					t.Errorf("got %v, %v; want %v", got, err, want)
				}
			}
		}
	}
}

func TestCrossingBoundaries(t *testing.T) {
	start := time.Unix(0, 0)
	span := Interval{Start: start, End: start.Add(time.Hour)}
	at, err := findCrossing(span, Rising, func(t time.Time) float64 { return t.Sub(start).Seconds() })
	if err != nil || !at.Equal(start) {
		t.Fatal(at, err)
	}
	_, err = findCrossing(span, Rising, func(t time.Time) float64 { return t.Sub(span.End).Seconds() })
	if err != ErrNoEvent {
		t.Fatal(err)
	}
}

func TestGrazingCrossings(t *testing.T) {
	// Both crossings occur between consecutive samples of the coarse search.
	peak := time.Date(2026, 3, 20, 12, 7, 30, 0, time.UTC)
	o := Observer{}
	rise, riseErr := o.TimeAtElevation(peak, 89.9, Rising, Geometric)
	set, setErr := o.TimeAtElevation(peak, 89.9, Setting, Geometric)
	if riseErr != nil || setErr != nil || !rise.Before(peak) || !set.After(peak) || set.Sub(rise) > time.Minute {
		t.Errorf("solar: %v %v, %v %v", rise, riseErr, set, setErr)
	}
	peak = time.Date(2026, 3, 10, 5, 0, 7, 0, time.UTC)
	o.Latitude = 63.303265
	rise, riseErr = o.Moonrise(peak)
	set, setErr = o.Moonset(peak)
	if riseErr != nil || setErr != nil || !rise.Before(peak) || !set.After(peak) || set.Sub(rise) > 15*time.Second {
		t.Errorf("lunar: %v %v, %v %v", rise, riseErr, set, setErr)
	}
}
