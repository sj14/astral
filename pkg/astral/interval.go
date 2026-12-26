package astral

import "time"

// Interval is the time between two events, which may span midnight.
type Interval struct{ Start, End time.Time }

// Duration returns elapsed time, accounting for time zone transitions.
func (i Interval) Duration() time.Duration { return i.End.Sub(i.Start) }

// Daylight returns sunrise on date and the following sunset.
func (o Observer) Daylight(date time.Time) (Interval, error) {
	return solarInterval(date, o.Sunrise, o.Sunset)
}

// SunsetToSunrise returns sunset on date and the following sunrise.
func (o Observer) SunsetToSunrise(date time.Time) (Interval, error) {
	return solarInterval(date, o.Sunset, o.Sunrise)
}

// Rahukaalam returns the weekday-specific eighth of daylight on date.
func (o Observer) Rahukaalam(date time.Time) (Interval, error) {
	return rahukaalam(o.Daylight(date))
}

// NightRahukaalam uses the night beginning at sunset on date and the
// weekday of that sunset, even when the selected eighth falls after midnight.
func (o Observer) NightRahukaalam(date time.Time) (Interval, error) {
	return rahukaalam(o.SunsetToSunrise(date))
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
func (o Observer) CivilNight(date time.Time) (Interval, error) {
	dusk := func(d time.Time) (time.Time, error) { return o.Dusk(d, Civil) }
	dawn := func(d time.Time) (time.Time, error) { return o.Dawn(d, Civil) }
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
		end, err = last(localDay(date).End)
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
func (o Observer) Twilight(date time.Time, direction Direction) (Interval, error) {
	anchor, err := o.horizonCrossing(date, direction)
	if err != nil {
		return Interval{}, err
	}
	return o.solarPeriod(anchor, Civil, direction)
}

// GoldenHour returns the interval between solar elevations of -4° and +6°.
// The +6° crossing falls on date.
func (o Observer) GoldenHour(date time.Time, direction Direction) (Interval, error) {
	anchor, err := o.TimeAtElevation(date, 6, direction, Apparent)
	if err != nil {
		return Interval{}, err
	}
	return o.solarPeriod(anchor, -4, direction)
}

// BlueHour returns the interval between solar elevations of -6° and -4°.
// The -4° crossing falls on date.
func (o Observer) BlueHour(date time.Time, direction Direction) (Interval, error) {
	anchor, err := o.TimeAtElevation(date, -4, direction, Apparent)
	if err != nil {
		return Interval{}, err
	}
	return o.solarPeriod(anchor, Civil, direction)
}

// Search the same half of the solar cycle, even across local midnight.
func (o Observer) solarPeriod(anchor time.Time, lower float64, direction Direction) (Interval, error) {
	span := Interval{Start: anchor, End: anchor.Add(12 * time.Hour)}
	if direction == Rising {
		span = Interval{Start: anchor.Add(-12 * time.Hour), End: anchor}
	}
	edge, err := findCrossing(span, direction, func(at time.Time) float64 {
		return o.SunPosition(at, Apparent).Elevation - lower
	})
	if err != nil {
		return Interval{}, ErrElevationNotReached
	}
	if direction == Rising {
		return Interval{Start: edge, End: anchor}, nil
	}
	return Interval{Start: anchor, End: edge}, nil
}
