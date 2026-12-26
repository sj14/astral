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

// TimeAtElevation returns when the Sun reaches elevation degrees on date.
// Use Apparent to include atmospheric refraction or Geometric to exclude it.
// Elevation must be between -90 and 90 degrees.
func (observer Observer) TimeAtElevation(date time.Time, elevation float64, direction Direction, refraction Refraction) (time.Time, error) {
	if math.IsNaN(elevation) || math.Abs(elevation) > 90 {
		return time.Time{}, errors.New("elevation must be between -90 and 90 degrees")
	}
	t, _, err := observer.transitOnDate(date, elevation, direction, "solar elevation", refraction)
	if unreachable(err) {
		return time.Time{}, fmt.Errorf("%w: sun never reaches %v degrees", ErrElevationNotReached, elevation)
	}
	return t, err
}

// Noon returns solar noon for the supplied date.
func (observer Observer) Noon(date time.Time) time.Time {
	_, noon := observer.solarDay(date)
	return noon
}

// Use UTC calendar labels for the search so DST cannot skip a candidate.
func (observer Observer) solarDay(date time.Time) (time.Time, time.Time) {
	y, m, d := date.Date()
	day := time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
	noonAt := func(day time.Time) time.Time {
		minutes := 720 - 4*observer.Longitude - equationOfTime(julianCentury(julianMidnight(day)))
		return utcOffsetOnDate(day, minutesToDuration(minutes).Truncate(time.Second)).In(date.Location())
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
func (observer Observer) Midnight(date time.Time) time.Time {
	day, _ := observer.solarDay(date)
	jc := julianCentury(julianMidnight(day) + 1 - observer.Longitude/360)
	minutes := -4*observer.Longitude - equationOfTime(jc)
	return utcOffsetOnDate(day, minutesToDuration(minutes).Truncate(time.Second)).In(date.Location())
}

// SunPosition returns the Sun's position at the supplied instant.
// Apparent corrects elevation for atmospheric refraction; Geometric excludes it.
func (observer Observer) SunPosition(at time.Time, refraction Refraction) Position {
	latitude := observer.Latitude
	longitude := observer.Longitude

	utc := at.UTC()

	t := julianCentury(JulianDay(at))
	solarDec := sunDeclination(t)
	eqTime := equationOfTime(t)

	solarTimeFix := eqTime + 4*longitude
	minutes := utc.Sub(utc.Truncate(24 * time.Hour)).Minutes()
	angle := properAngle((minutes+solarTimeFix)/4) - 180
	east, north, up := horizontalComponents(latitude, radians(solarDec), radians(angle))
	azimuth := properAngle(degrees(math.Atan2(east, north)))
	zenith := degrees(math.Atan2(math.Hypot(east, north), up))
	if refraction == Apparent {
		zenith -= refractionAtZenith(zenith)
	}
	return Position{Azimuth: azimuth, Elevation: 90 - zenith}
}

// Dawn returns the rising crossing of a signed elevation in [-90, 0] degrees.
func (observer Observer) Dawn(date time.Time, elevation float64) (time.Time, error) {
	return observer.twilightCrossing(date, elevation, Rising, "dawn")
}

// Dusk returns the setting crossing of a signed elevation in [-90, 0] degrees.
func (observer Observer) Dusk(date time.Time, elevation float64) (time.Time, error) {
	return observer.twilightCrossing(date, elevation, Setting, "dusk")
}

func (observer Observer) twilightCrossing(date time.Time, elevation float64, direction Direction, event string) (time.Time, error) {
	if math.IsNaN(elevation) || elevation < -90 || elevation > 0 {
		return time.Time{}, errors.New("twilight elevation must be between -90 and 0 degrees")
	}
	at, _, err := observer.transitOnDate(date, elevation, direction, event, Apparent)
	if unreachable(err) {
		return time.Time{}, fmt.Errorf("%w: sun never reaches %v degrees below the horizon", ErrElevationNotReached, -elevation)
	}
	return at, err
}

var (
	// ErrNoEvent means no crossing fell on the requested calendar date.
	ErrNoEvent = errors.New("no event on the specified date")
	// ErrAlwaysBelow means the sun stays below the apparent horizon.
	ErrAlwaysBelow = errors.New("sun is always below the horizon on this day, at this location")
	// ErrAlwaysAbove means the sun stays above the apparent horizon.
	ErrAlwaysAbove = errors.New("sun is always above the horizon on this day, at this location")

	// ErrElevationNotReached means the sun does not cross a required elevation
	// other than the apparent horizon. Use errors.Is to check for it.
	ErrElevationNotReached = errors.New("unreachable solar elevation")
)

// Sunrise returns sunrise on date, or ErrAlwaysAbove or ErrAlwaysBelow for polar conditions.
func (observer Observer) Sunrise(date time.Time) (time.Time, error) {
	t, _, err := observer.transitOnDate(date, horizonElevation, Rising, "sunrise", Apparent)
	return t, horizonError(err)
}

// Sunset returns sunset on date, or ErrAlwaysAbove or ErrAlwaysBelow for polar conditions.
func (observer Observer) Sunset(date time.Time) (time.Time, error) {
	t, _, err := observer.transitOnDate(date, horizonElevation, Setting, "sunset", Apparent)
	return t, horizonError(err)
}
