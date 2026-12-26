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

// SunDirection selects the rising or setting part of the solar day.
type SunDirection int

const (
	SunDirectionRising  SunDirection = 1
	SunDirectionSetting SunDirection = -1
)

// Standard solar depressions in degrees below the horizon.
const (
	DepressionCivil        float64 = 6.0
	DepressionNautical     float64 = 12.0
	DepressionAstronomical float64 = 18.0
)

// TimeAtElevation returns the time the Sun reaches the specified elevation
// in degrees, including atmospheric refraction. Values above 90 select the
// setting Sun at 180 minus the supplied elevation.
func TimeAtElevation(observer Observer, elevation float64, date time.Time, direction SunDirection) (time.Time, error) {
	return TimeAtElevationWithRefraction(observer, elevation, date, direction, Apparent)
}

// TimeAtElevationWithRefraction is like TimeAtElevation but allows callers
// to disable atmospheric refraction for a geometric elevation.
func TimeAtElevationWithRefraction(observer Observer, elevation float64, date time.Time, direction SunDirection, refraction Refraction) (time.Time, error) {
	if elevation > 90.0 {
		elevation = 180.0 - elevation
		direction = SunDirectionSetting
	}

	zenith := 90 - elevation
	t, err := transitOnDate(observer, date, zenith, direction, "solar elevation", refraction)
	if errors.Is(err, ErrElevationNotReached) {
		return time.Time{}, fmt.Errorf("%w: sun never reaches %v degrees", err, elevation)
	}
	return t, err
}

// Noon returns solar noon for the supplied date.
func Noon(observer Observer, date time.Time) time.Time {
	jc := julianCentury(julianMidnight(date))
	minutes := 720 - 4*observer.Longitude - equationOfTime(jc)
	return utcOffsetOnDate(date, minutesToDuration(minutes).Truncate(time.Second))
}

// Midnight returns solar midnight near the start of date, possibly on the previous day.
func Midnight(observer Observer, date time.Time) time.Time {
	jc := julianCentury(julianMidnight(date) + 1 - observer.Longitude/360)
	minutes := -4*observer.Longitude - equationOfTime(jc)
	return utcOffsetOnDate(date, minutesToDuration(minutes).Truncate(time.Second))
}

// ZenithAndAzimuth returns the solar zenith and clockwise bearing from north in degrees.
func ZenithAndAzimuth(observer Observer, at time.Time, refraction Refraction) (float64, float64) {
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
	cosZenith := sinLat*sinDec + cosLat*cosDec*math.Cos(radians(angle))
	cosZenith = max(-1, min(1, cosZenith))
	zenith := degrees(math.Acos(cosZenith))
	azDenom := cosLat * math.Sin(radians(zenith))
	azimuth := 0.0
	if math.Abs(azDenom) > 0.001 {
		azRad := (sinLat*cosZenith - sinDec) / azDenom
		azRad = max(-1, min(1, azRad))
		azimuth = 180.0 - degrees(math.Acos(azRad))

		if angle > 0.0 {
			azimuth = -azimuth
		}
	} else if latitude > 0 {
		azimuth = 180
	}

	if azimuth < 0.0 {
		azimuth = azimuth + 360.0
	}
	if refraction == Apparent {
		zenith -= refractionAtZenith(zenith)
	}
	return zenith, azimuth
}

// Zenith returns the solar zenith angle in degrees.
func Zenith(observer Observer, at time.Time, refraction Refraction) float64 {
	zenith, _ := ZenithAndAzimuth(observer, at, refraction)
	return zenith
}

// Azimuth returns the solar bearing in degrees clockwise from north.
func Azimuth(observer Observer, at time.Time) float64 {
	_, azimuth := ZenithAndAzimuth(observer, at, Apparent)
	return azimuth
}

// Elevation returns the solar angle in degrees above the horizontal.
func Elevation(observer Observer, at time.Time, refraction Refraction) float64 {
	return 90.0 - Zenith(observer, at, refraction)
}

// Dawn returns the time the rising Sun reaches depression degrees below the horizon.
func Dawn(observer Observer, date time.Time, depression float64) (time.Time, error) {
	t, err := transitOnDate(observer, date, 90.0+depression, SunDirectionRising, "dawn", Apparent)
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
func Sunrise(observer Observer, date time.Time) (time.Time, error) {
	return transitOnDate(observer, date, horizonZenith, SunDirectionRising, "sunrise", Apparent)
}

// Sunset returns sunset on date, or ErrAlwaysAbove or ErrAlwaysBelow for polar conditions.
func Sunset(observer Observer, date time.Time) (time.Time, error) {
	return transitOnDate(observer, date, horizonZenith, SunDirectionSetting, "sunset", Apparent)
}

// Dusk returns the time the setting Sun reaches depression degrees below the horizon.
func Dusk(observer Observer, date time.Time, depression float64) (time.Time, error) {
	t, err := transitOnDate(observer, date, 90.0+depression, SunDirectionSetting, "dusk", Apparent)
	if errors.Is(err, ErrElevationNotReached) {
		return t, fmt.Errorf("%w: sun never reaches %v degrees below the horizon", err, depression)
	}
	return t, err
}

// Daylight returns sunrise on date and the following sunset.
func Daylight(observer Observer, date time.Time) (time.Time, time.Time, error) {
	return solarInterval(observer, date, Sunrise, Sunset)
}

// SunsetToSunrise returns sunset on date and the following sunrise.
func SunsetToSunrise(observer Observer, date time.Time) (time.Time, time.Time, error) {
	return solarInterval(observer, date, Sunset, Sunrise)
}

// Night returns civil dusk on date and the following civil dawn.
func Night(observer Observer, date time.Time) (time.Time, time.Time, error) {
	dusk := func(o Observer, d time.Time) (time.Time, error) { return Dusk(o, d, DepressionCivil) }
	dawn := func(o Observer, d time.Time) (time.Time, error) { return Dawn(o, d, DepressionCivil) }
	return solarInterval(observer, date, dusk, dawn)
}

func solarInterval(observer Observer, date time.Time, first, last func(Observer, time.Time) (time.Time, error)) (time.Time, time.Time, error) {
	start, err := first(observer, date)
	if err != nil {
		return time.Time{}, time.Time{}, err
	}
	// The calendar day can begin during either daylight or darkness.
	end, err := last(observer, date)
	if err != nil || !end.After(start) {
		end, err = last(observer, date.AddDate(0, 0, 1))
	}
	if err != nil {
		return time.Time{}, time.Time{}, err
	}
	return start, end, nil
}

// Twilight returns the interval between civil dawn and sunrise or between
// sunset and civil dusk. Sunrise or sunset falls on the requested date in
// date's location. The other endpoint may fall on an adjacent date.
//
// If the sun does not cross the horizon, Twilight returns ErrAlwaysBelow or
// ErrAlwaysAbove. If it crosses the horizon but never reaches -6 degrees,
// Twilight returns ErrElevationNotReached.
func Twilight(observer Observer, date time.Time, direction SunDirection) (time.Time, time.Time, error) {
	return periodOnDate(observer, date, 90+6, horizonZenith, direction, "twilight")
}

// GoldenHour returns the interval between solar elevations of -4° and +6°.
// The +6° crossing falls on date.
func GoldenHour(observer Observer, date time.Time, direction SunDirection) (time.Time, time.Time, error) {
	return periodOnDate(observer, date, 90+4, 90-6, direction, "golden hour")
}

// BlueHour returns the interval between solar elevations of -6° and -4°.
// The -4° crossing falls on date.
func BlueHour(observer Observer, date time.Time, direction SunDirection) (time.Time, time.Time, error) {
	return periodOnDate(observer, date, 90+6, 90+4, direction, "blue hour")
}
