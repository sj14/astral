package astral

import (
	"errors"
	"fmt"
	"math"
	"time"
)

// The Sun's upper limb crosses the horizon when its center is one radius below it.
const horizonElevation = -16.0 / 60

// Refraction selects whether a solar calculation includes atmospheric refraction.
type Refraction bool

const (
	Geometric Refraction = false // Exclude atmospheric refraction.
	Apparent  Refraction = true  // Apply standard atmospheric refraction.
)

// Direction selects the rising or setting part of a solar or lunar cycle.
type Direction uint8

const (
	Rising Direction = iota
	Setting
)

// Standard solar elevations in degrees below the horizon (negative).
const (
	Civil        = -6.0
	Nautical     = -12.0
	Astronomical = -18.0
)

// TimeAtElevation returns when the Sun's center reaches elevation degrees
// above the horizontal on date. Observer height does not shift this angle.
// Use Apparent to include atmospheric refraction or Geometric to exclude it.
// Elevation must be between -90 and 90 degrees.
func (o Observer) TimeAtElevation(date time.Time, elevation float64, direction Direction, refraction Refraction) (time.Time, error) {
	if math.IsNaN(elevation) || math.Abs(elevation) > 90 {
		return time.Time{}, errors.New("elevation must be between -90 and 90 degrees")
	}
	t, err := o.solarCrossing(date, elevation, direction, refraction)
	if err == errAboveTarget || err == errBelowTarget {
		return time.Time{}, fmt.Errorf("%w: sun never reaches %v degrees", ErrElevationNotReached, elevation)
	}
	return t, err
}

// Noon returns solar noon for the supplied date.
func (o Observer) Noon(date time.Time) time.Time {
	_, noon := o.solarDay(date)
	return noon
}

// Use UTC calendar labels for the search so DST cannot skip a candidate.
func (o Observer) solarDay(date time.Time) (time.Time, time.Time) {
	y, m, d := date.Date()
	day := time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
	noonAt := func(day time.Time) time.Time {
		return o.transit(day.Add(12*time.Hour)).In(date.Location())
	}
	noon := noonAt(day)
	if !sameCalendarDay(noon, date) {
		step := 1
		if noon.After(date) {
			step = -1
		}
		day = day.AddDate(0, 0, step)
		noon = noonAt(day)
	}
	return day, noon
}

// Midnight returns solar midnight near the start of date, possibly on the previous day.
func (o Observer) Midnight(date time.Time) time.Time {
	day, _ := o.solarDay(date)
	return o.transit(day).In(date.Location())
}

// Evaluate the equation of time at the estimated transit itself.
func (o Observer) transit(utc time.Time) time.Time {
	mean := utc.Add(minutesToDuration(-4 * o.Longitude))
	at := mean
	for range 2 {
		at = mean.Add(-minutesToDuration(equationOfTime(julianCentury(JulianDay(at)))))
	}
	return at.Round(time.Second)
}

// SunPosition returns the Sun's position at the supplied instant.
// Apparent corrects elevation for atmospheric refraction; Geometric excludes it.
func (o Observer) SunPosition(at time.Time, refraction Refraction) Position {
	latitude := o.Latitude
	longitude := o.Longitude

	utc := at.UTC()

	t := julianCentury(JulianDay(at))
	solarDec := sunDeclination(t)
	eqTime := equationOfTime(t)

	solarTimeFix := eqTime + 4*longitude
	minutes := utc.Sub(utc.Truncate(24 * time.Hour)).Minutes()
	angle := normalizeDegrees((minutes+solarTimeFix)/4) - 180
	east, north, up := horizontalComponents(latitude, radians(solarDec), radians(angle))
	p := horizontalPosition(east, north, up)
	if refraction == Apparent {
		p.Elevation += refractionAtElevation(p.Elevation)
	}
	return p
}

// Dawn returns the rising crossing of a signed elevation in [-90, 0] degrees.
func (o Observer) Dawn(date time.Time, elevation float64) (time.Time, error) {
	return o.twilightCrossing(date, elevation, Rising)
}

// Dusk returns the setting crossing of a signed elevation in [-90, 0] degrees.
func (o Observer) Dusk(date time.Time, elevation float64) (time.Time, error) {
	return o.twilightCrossing(date, elevation, Setting)
}

func (o Observer) twilightCrossing(date time.Time, elevation float64, direction Direction) (time.Time, error) {
	if math.IsNaN(elevation) || elevation < -90 || elevation > 0 {
		return time.Time{}, errors.New("twilight elevation must be between -90 and 0 degrees")
	}
	at, err := o.TimeAtElevation(date, elevation, direction, Apparent)
	if errors.Is(err, ErrElevationNotReached) {
		return time.Time{}, fmt.Errorf("%w: sun never reaches %v degrees below the horizon", ErrElevationNotReached, -elevation)
	}
	return at, err
}

var (
	// ErrNoEvent matches all missing crossings via errors.Is.
	ErrNoEvent = errors.New("no event on the specified date")
	// ErrAlwaysBelow means the sun stays below the apparent horizon.
	ErrAlwaysBelow = fmt.Errorf("%w: sun is always below the horizon", ErrNoEvent)
	// ErrAlwaysAbove means the sun stays above the apparent horizon.
	ErrAlwaysAbove = fmt.Errorf("%w: sun is always above the horizon", ErrNoEvent)

	// ErrElevationNotReached means the sun does not cross a required elevation
	// other than the apparent horizon. Use errors.Is to check for it.
	ErrElevationNotReached = fmt.Errorf("%w: unreachable solar elevation", ErrNoEvent)
)

// Sunrise returns sunrise on date, or ErrAlwaysAbove or ErrAlwaysBelow for polar conditions.
func (o Observer) Sunrise(date time.Time) (time.Time, error) {
	return o.horizonCrossing(date, Rising)
}

// Sunset returns sunset on date, or ErrAlwaysAbove or ErrAlwaysBelow for polar conditions.
func (o Observer) Sunset(date time.Time) (time.Time, error) {
	return o.horizonCrossing(date, Setting)
}
