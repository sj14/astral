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
type Direction bool

const (
	Rising  Direction = false
	Setting Direction = true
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

// Midnight returns solar midnight near the start of date, possibly on the previous day.
func (o Observer) Midnight(date time.Time) time.Time {
	day, _ := o.solarDay(date)
	return o.transit(day).In(date.Location())
}

// SunPosition returns the Sun's position at the supplied instant.
// Apparent corrects elevation for atmospheric refraction; Geometric excludes it.
func (o Observer) SunPosition(at time.Time, refraction Refraction) Position {
	east, north, up := o.solarComponents(at)
	return Position{
		Azimuth:   azimuth(east, north),
		Elevation: solarElevation(east, north, up, refraction),
	}
}

// Dawn returns the rising crossing of a signed elevation in [-90, 0] degrees.
func (o Observer) Dawn(date time.Time, elevation float64) (time.Time, error) {
	return o.twilightCrossing(date, elevation, Rising)
}

// Dusk returns the setting crossing of a signed elevation in [-90, 0] degrees.
func (o Observer) Dusk(date time.Time, elevation float64) (time.Time, error) {
	return o.twilightCrossing(date, elevation, Setting)
}

// Sunrise returns sunrise on date, or ErrAlwaysAbove or ErrAlwaysBelow for polar conditions.
func (o Observer) Sunrise(date time.Time) (time.Time, error) {
	return o.horizonCrossing(date, Rising)
}

// Sunset returns sunset on date, or ErrAlwaysAbove or ErrAlwaysBelow for polar conditions.
func (o Observer) Sunset(date time.Time) (time.Time, error) {
	return o.horizonCrossing(date, Setting)
}
