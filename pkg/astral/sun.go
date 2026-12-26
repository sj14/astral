package astral

import (
	"errors"
	"fmt"
	"math"
	"time"
)

// Using 32 arc minutes as sun's apparent diameter
const horizonZenith = 90 + 32.0/(60.0*2.0)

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
	return TimeAtElevationWithRefraction(observer, elevation, date, direction, true)
}

// TimeAtElevationWithRefraction is like TimeAtElevation but allows callers
// to disable atmospheric refraction for a geometric elevation.
func TimeAtElevationWithRefraction(observer Observer, elevation float64, date time.Time, direction SunDirection, withRefraction bool) (time.Time, error) {
	if elevation > 90.0 {
		elevation = 180.0 - elevation
		direction = SunDirectionSetting
	}

	zenith := 90 - elevation
	t, err := transitOnDate(observer, date, zenith, direction, "solar elevation", withRefraction)
	if errors.Is(err, ErrElevationNotReached) {
		return time.Time{}, fmt.Errorf("%w: sun never reaches %v degrees", err, elevation)
	}
	return t, err
}

// Noon returns solar noon for the supplied date.
func Noon(observer Observer, date time.Time) time.Time {
	jc := julianCentury(julianMidnight(date))
	eqTime := equationOfTime(jc)
	timeUTC := (720.0 - (4 * observer.Longitude) - eqTime) / 60.0

	hour := int(timeUTC)
	minute := int((timeUTC - float64(hour)) * 60)
	second := int((((timeUTC - float64(hour)) * 60.0) - float64(minute)) * 60)

	if second > 59 {
		second -= 60
		minute += 1
	} else if second < 0 {
		second += 60
		minute -= 1
	}
	if minute > 59 {
		minute -= 60
		hour += 1
	} else if minute < 0 {
		minute += 60
		hour -= 1
	}
	if hour > 23 {
		hour -= 24
		date = date.AddDate(0, 0, 1)
	} else if hour < 0 {
		hour += 24
		date = date.AddDate(0, 0, -1)
	}
	noon := time.Date(date.Year(), date.Month(), date.Day(), hour, minute, second, 0, time.UTC).In(date.Location())
	return noon
}

// Midnight returns solar midnight near the start of date, possibly on the previous day.
func Midnight(observer Observer, date time.Time) time.Time {
	jd := julianMidnight(date) + 0.5 // noon
	newt := julianCentury(jd + 0.5 + -observer.Longitude/360.0)

	eqTime := equationOfTime(newt)
	timeUTC := (-observer.Longitude * 4.0) - eqTime

	timeUTC = timeUTC / 60.0
	hour := int(timeUTC)
	minute := int((timeUTC - float64(hour)) * 60)
	second := int((((timeUTC - float64(hour)) * 60) - float64(minute)) * 60)

	if second > 59 {
		second -= 60
		minute += 1
	} else if second < 0 {
		second += 60
		minute -= 1
	}

	if minute > 59 {
		minute -= 60
		hour += 1
	} else if minute < 0 {
		minute += 60
		hour -= 1
	}

	if hour < 0 {
		hour += 24
		date = date.AddDate(0, 0, -1)
	}
	return time.Date(date.Year(), date.Month(), date.Day(), hour, minute, second, 0, time.UTC).In(date.Location())
}

// ZenithAndAzimuth returns the solar zenith and clockwise bearing from north in degrees.
func ZenithAndAzimuth(observer Observer, at time.Time, withRefraction bool) (float64, float64) {
	latitude := observer.Latitude

	if observer.Latitude > 89.8 {
		latitude = 89.8
	} else if observer.Latitude < -89.8 {
		latitude = -89.8
	}
	longitude := observer.Longitude

	utc := at.UTC()

	t := julianCentury(JulianDay(at))
	solarDec := sunDeclination(t)
	eqTime := equationOfTime(t)

	solarTimeFix := eqTime - (4.0 * -longitude)
	trueSolarTime := float64(utc.Hour())*60.0 + float64(utc.Minute()) + float64(utc.Second())/60.0 + solarTimeFix
	//    in minutes as a float, fractional part is seconds

	for trueSolarTime > 1440 {
		trueSolarTime = trueSolarTime - 1440
	}

	angle := trueSolarTime/4.0 - 180.0
	//    Thanks to Louis Schwarzmayr for the next line:
	if angle < -180 {
		angle = angle + 360.0
	}

	hourAngleRad := radians(angle)

	csz := math.Sin(radians(latitude))*math.Sin(radians(solarDec)) + math.Cos(radians(latitude))*math.Cos(radians(solarDec))*math.Cos(hourAngleRad)

	if csz > 1.0 {
		csz = 1.0
	} else if csz < -1.0 {
		csz = -1.0
	}

	zenith := degrees(math.Acos(csz))

	azDenom := math.Cos(radians(latitude)) * math.Sin(radians(zenith))

	azimuth := 0.0
	if math.Abs(azDenom) > 0.001 {
		azRad := ((math.Sin(radians(latitude)) * math.Cos(radians(zenith))) - math.Sin(radians(solarDec))) / azDenom

		if math.Abs(azRad) > 1.0 {
			if azRad < 0 {
				azRad = -1.0
			} else {
				azRad = 1.0
			}
		}
		azimuth = 180.0 - degrees(math.Acos(azRad))

		if angle > 0.0 {
			azimuth = -azimuth
		}
	} else {
		if latitude > 0.0 {
			azimuth = 180.0
		} else {
			azimuth = 0.0
		}
	}

	if azimuth < 0.0 {
		azimuth = azimuth + 360.0
	}
	if withRefraction {
		zenith -= refractionAtZenith(zenith)
	}
	return zenith, azimuth
}

// Zenith returns the solar zenith angle in degrees.
func Zenith(observer Observer, at time.Time, withRefraction bool) float64 {
	zenith, _ := ZenithAndAzimuth(observer, at, withRefraction)
	return zenith
}

// Azimuth returns the solar bearing in degrees clockwise from north.
func Azimuth(observer Observer, at time.Time) float64 {
	_, azimuth := ZenithAndAzimuth(observer, at, true)
	return azimuth
}

// Elevation returns the solar angle in degrees above the horizontal.
func Elevation(observer Observer, at time.Time, withRefraction bool) float64 {
	return 90.0 - Zenith(observer, at, withRefraction)
}

// Dawn returns the time the rising Sun reaches depression degrees below the horizon.
func Dawn(observer Observer, date time.Time, depression float64) (time.Time, error) {
	t, err := transitOnDate(observer, date, 90.0+depression, SunDirectionRising, "dawn", true)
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
	return transitOnDate(observer, date, horizonZenith, SunDirectionRising, "sunrise", true)
}

// Sunset returns sunset on date, or ErrAlwaysAbove or ErrAlwaysBelow for polar conditions.
func Sunset(observer Observer, date time.Time) (time.Time, error) {
	return transitOnDate(observer, date, horizonZenith, SunDirectionSetting, "sunset", true)
}

// Dusk returns the time the setting Sun reaches depression degrees below the horizon.
func Dusk(observer Observer, date time.Time, depression float64) (time.Time, error) {
	t, err := transitOnDate(observer, date, 90.0+depression, SunDirectionSetting, "dusk", true)
	if errors.Is(err, ErrElevationNotReached) {
		return t, fmt.Errorf("%w: sun never reaches %v degrees below the horizon", err, depression)
	}
	return t, err
}

// Daylight returns sunrise and sunset on date.
func Daylight(observer Observer, date time.Time) (time.Time, time.Time, error) {
	start, err := Sunrise(observer, date)
	if err != nil {
		return time.Time{}, time.Time{}, err
	}
	end, err := Sunset(observer, date)
	if err != nil {
		return time.Time{}, time.Time{}, err
	}
	return start, end, nil
}

// Night returns civil dusk on date and civil dawn the next day.
func Night(observer Observer, date time.Time) (time.Time, time.Time, error) {
	start, err := Dusk(observer, date, 6)
	if err != nil {
		return time.Time{}, time.Time{}, err
	}
	tomorrow := date.AddDate(0, 0, 1)
	end, err := Dawn(observer, tomorrow, 6)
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
