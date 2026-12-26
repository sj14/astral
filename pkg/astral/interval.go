package astral

import "time"

// Interval is the time between two events, which may span midnight.
type Interval struct{ Start, End time.Time }

// Duration returns elapsed time, accounting for time zone transitions.
func (i Interval) Duration() time.Duration { return i.End.Sub(i.Start) }

// Daylight returns sunrise on date and the following sunset.
func (observer Observer) Daylight(date time.Time) (Interval, error) {
	return solarInterval(date, observer.Sunrise, observer.Sunset)
}

// SunsetToSunrise returns sunset on date and the following sunrise.
func (observer Observer) SunsetToSunrise(date time.Time) (Interval, error) {
	return solarInterval(date, observer.Sunset, observer.Sunrise)
}

// Rahukaalam returns the weekday-specific eighth of daylight on date.
func (observer Observer) Rahukaalam(date time.Time) (Interval, error) {
	return rahukaalam(observer.Daylight(date))
}

// NightRahukaalam uses the night beginning at sunset on date and the
// weekday of that sunset, even when the selected eighth falls after midnight.
func (observer Observer) NightRahukaalam(date time.Time) (Interval, error) {
	return rahukaalam(observer.SunsetToSunrise(date))
}

func rahukaalam(span Interval, err error) (Interval, error) {
	if err != nil {
		return Interval{}, err
	}
	return span.Rahukaalam(), nil
}

// Rahukaalam selects the eighth determined by the weekday at the start of the interval.
func (span Interval) Rahukaalam() Interval {
	// Zero-based eighths in time.Weekday order, starting with Sunday.
	index := [...]time.Duration{7, 1, 6, 4, 5, 3, 2}[span.Start.Weekday()]
	duration := span.Duration()
	boundary := func(i time.Duration) time.Time {
		// Divide before multiplying so long intervals cannot overflow.
		return span.Start.Add(duration/8*i + duration%8*i/8)
	}
	return Interval{Start: boundary(index), End: boundary(index + 1)}
}

// CivilNight returns civil dusk on date and the following civil dawn.
func (observer Observer) CivilNight(date time.Time) (Interval, error) {
	dusk := func(d time.Time) (time.Time, error) { return observer.Dusk(d, Civil) }
	dawn := func(d time.Time) (time.Time, error) { return observer.Dawn(d, Civil) }
	return solarInterval(date, dusk, dawn)
}

func solarInterval(date time.Time, first, last func(time.Time) (time.Time, error)) (Interval, error) {
	start, err := first(date)
	if err != nil {
		return Interval{}, err
	}
	// The calendar day can begin during either daylight or darkness.
	end, err := last(date)
	if err != nil || !end.After(start) {
		end, err = last(date.AddDate(0, 0, 1))
	}
	if err != nil {
		return Interval{}, err
	}
	return Interval{Start: start, End: end}, nil
}

// Twilight returns the interval between civil dawn and sunrise or between
// sunset and civil dusk. Sunrise or sunset falls on the requested date in
// date's location. The other endpoint may fall on an adjacent date.
//
// If the sun does not cross the horizon, Twilight returns ErrAlwaysBelow or
// ErrAlwaysAbove. If it crosses the horizon but never reaches -6 degrees,
// Twilight returns ErrElevationNotReached.
func (observer Observer) Twilight(date time.Time, direction Direction) (Interval, error) {
	return observer.periodOnDate(date, Civil, horizonElevation, direction, "twilight", horizonError)
}

// GoldenHour returns the interval between solar elevations of -4° and +6°.
// The +6° crossing falls on date.
func (observer Observer) GoldenHour(date time.Time, direction Direction) (Interval, error) {
	return observer.periodOnDate(date, -4, 6, direction, "golden hour", elevationError)
}

// BlueHour returns the interval between solar elevations of -6° and -4°.
// The -4° crossing falls on date.
func (observer Observer) BlueHour(date time.Time, direction Direction) (Interval, error) {
	return observer.periodOnDate(date, Civil, -4, direction, "blue hour", elevationError)
}
