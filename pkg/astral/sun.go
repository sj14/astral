package astral

import (
	"errors"
	"fmt"
	"math"
	"time"
)

// Using 32 arc minutes as sun's apparent diameter
const horizonZenith = 90 + 32.0/(60.0*2.0)

// Refraction selects whether a solar calculation includes atmospheric refraction.
type Refraction bool

const (
	Geometric Refraction = false // Exclude atmospheric refraction.
	Apparent  Refraction = true  // Apply standard atmospheric refraction.
)

// Direction selects the rising or setting part of the solar day.
type Direction uint8

const (
	Rising Direction = iota
	Setting
)

// Standard solar depressions in degrees below the horizon.
const (
	Civil        float64 = 6.0
	Nautical     float64 = 12.0
	Astronomical float64 = 18.0
)

// TimeAtElevation returns when the Sun reaches elevation degrees on date.
// Use Apparent to include atmospheric refraction or Geometric to exclude it.
// Elevation must be between -90 and 90 degrees.
func (observer Observer) TimeAtElevation(date time.Time, elevation float64, direction Direction, refraction Refraction) (time.Time, error) {
	if math.IsNaN(elevation) || math.Abs(elevation) > 90 {
		return time.Time{}, errors.New("elevation must be between -90 and 90 degrees")
	}
	zenith := 90 - elevation
	t, _, err := transitOnDate(observer, date, zenith, direction, "solar elevation", refraction)
	if errors.Is(err, ErrElevationNotReached) {
		return time.Time{}, fmt.Errorf("%w: sun never reaches %v degrees", err, elevation)
	}
	return t, err
}

// Noon returns solar noon for the supplied date.
func (observer Observer) Noon(date time.Time) time.Time {
	jc := julianCentury(julianMidnight(date))
	minutes := 720 - 4*observer.Longitude - equationOfTime(jc)
	return utcOffsetOnDate(date, minutesToDuration(minutes).Truncate(time.Second))
}

// Midnight returns solar midnight near the start of date, possibly on the previous day.
func (observer Observer) Midnight(date time.Time) time.Time {
	jc := julianCentury(julianMidnight(date) + 1 - observer.Longitude/360)
	minutes := -4*observer.Longitude - equationOfTime(jc)
	return utcOffsetOnDate(date, minutesToDuration(minutes).Truncate(time.Second))
}

// SunPosition returns the Sun's position at the supplied instant.
// Apparent corrects elevation for atmospheric refraction; Geometric excludes it.
func (observer Observer) SunPosition(at time.Time, refraction Refraction) Position {
	latitude := solarLatitude(observer.Latitude)
	longitude := observer.Longitude

	utc := at.UTC()

	t := julianCentury(JulianDay(at))
	solarDec := sunDeclination(t)
	eqTime := equationOfTime(t)

	solarTimeFix := eqTime + 4*longitude
	minutes := float64(utc.Hour()*60+utc.Minute()) + float64(utc.Second())/60
	angle := properAngle((minutes+solarTimeFix)/4) - 180
	sinLat, cosLat := math.Sincos(radians(latitude))
	sinDec, cosDec := math.Sincos(radians(solarDec))
	sinHour, cosHour := math.Sincos(radians(angle))
	east := -cosDec * sinHour
	north := cosLat*sinDec - sinLat*cosDec*cosHour
	up := sinLat*sinDec + cosLat*cosDec*cosHour
	azimuth := properAngle(degrees(math.Atan2(east, north)))
	zenith := degrees(math.Atan2(math.Hypot(east, north), up))
	if refraction == Apparent {
		zenith -= refractionAtZenith(zenith)
	}
	return Position{Azimuth: azimuth, Elevation: 90 - zenith}
}

// Dawn returns the time the rising Sun reaches depression degrees below the horizon.
func (observer Observer) Dawn(date time.Time, depression float64) (time.Time, error) {
	t, _, err := transitOnDate(observer, date, 90.0+depression, Rising, "dawn", Apparent)
	if errors.Is(err, ErrElevationNotReached) {
		return t, fmt.Errorf("%w: sun never reaches %v degrees below the horizon", err, depression)
	}
	return t, err
}

var (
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
	t, _, err := transitOnDate(observer, date, horizonZenith, Rising, "sunrise", Apparent)
	return t, err
}

// Sunset returns sunset on date, or ErrAlwaysAbove or ErrAlwaysBelow for polar conditions.
func (observer Observer) Sunset(date time.Time) (time.Time, error) {
	t, _, err := transitOnDate(observer, date, horizonZenith, Setting, "sunset", Apparent)
	return t, err
}

// Dusk returns the time the setting Sun reaches depression degrees below the horizon.
func (observer Observer) Dusk(date time.Time, depression float64) (time.Time, error) {
	t, _, err := transitOnDate(observer, date, 90.0+depression, Setting, "dusk", Apparent)
	if errors.Is(err, ErrElevationNotReached) {
		return t, fmt.Errorf("%w: sun never reaches %v degrees below the horizon", err, depression)
	}
	return t, err
}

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
	// Zero-based eighths in time.Weekday order, starting with Sunday.
	index := [...]time.Duration{7, 1, 6, 4, 5, 3, 2}[span.Start.Weekday()]
	duration := span.Duration()
	return Interval{
		Start: span.Start.Add(duration * index / 8),
		End:   span.Start.Add(duration * (index + 1) / 8),
	}, nil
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
	return periodOnDate(observer, date, 90+6, horizonZenith, direction, "twilight")
}

// GoldenHour returns the interval between solar elevations of -4° and +6°.
// The +6° crossing falls on date.
func (observer Observer) GoldenHour(date time.Time, direction Direction) (Interval, error) {
	return periodOnDate(observer, date, 90+4, 90-6, direction, "golden hour")
}

// BlueHour returns the interval between solar elevations of -6° and -4°.
// The -4° crossing falls on date.
func (observer Observer) BlueHour(date time.Time, direction Direction) (Interval, error) {
	return periodOnDate(observer, date, 90+6, 90+4, direction, "blue hour")
}
