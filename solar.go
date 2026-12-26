package astral

import (
	"fmt"
	"math"
	"time"
)

// utcOffsetOnDate measures an offset from UTC midnight of the supplied calendar date.
func utcOffsetOnDate(date time.Time, offset time.Duration) time.Time {
	y, m, d := date.Date()
	midnight := time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
	return midnight.Add(offset).In(date.Location())
}

func minutesToDuration(minutes float64) time.Duration {
	return time.Duration(minutes * float64(time.Minute))
}

// Calculate the geometric mean longitude of the sun.
func sunMeanLongitude(jc float64) float64 {
	l0 := 280.46646 + jc*(36000.76983+0.0003032*jc)
	return math.Mod(l0, 360)
}

// Calculate the geometric mean anomaly of the sun.
func sunMeanAnomaly(jc float64) float64 {
	return 357.52911 + jc*(35999.05029-0.0001537*jc)
}

// Calculate the eccentricity of Earth's orbit.
func earthOrbitEccentricity(jc float64) float64 {
	return 0.016708634 - jc*(0.000042037+0.0000001267*jc)
}

// Calculate the equation of the center of the sun.
func sunEquationOfCenter(jc float64) float64 {
	m := sunMeanAnomaly(jc)

	mrad := radians(m)
	sinm := math.Sin(mrad)
	sin2m := math.Sin(mrad + mrad)
	sin3m := math.Sin(mrad + mrad + mrad)

	c := sinm*(1.914602-jc*(0.004817+0.000014*jc)) + sin2m*(0.019993-0.000101*jc) + sin3m*0.000289
	return c
}

// Calculate the sun's true longitude.
func sunTrueLongitude(jc float64) float64 {
	l0 := sunMeanLongitude(jc)
	c := sunEquationOfCenter(jc)

	return l0 + c
}

func sunApparentLongitude(jc float64) float64 {
	trueLongitude := sunTrueLongitude(jc)

	omega := 125.04 - 1934.136*jc
	return trueLongitude - 0.00569 - 0.00478*math.Sin(radians(omega))
}

func meanObliquityOfEcliptic(jc float64) float64 {
	seconds := 21.448 - jc*(46.815+jc*(0.00059-jc*(0.001813)))
	return 23.0 + (26.0+(seconds/60.0))/60.0
}

func obliquityCorrection(jc float64) float64 {
	e0 := meanObliquityOfEcliptic(jc)

	omega := 125.04 - 1934.136*jc
	return e0 + 0.00256*math.Cos(radians(omega))
}

// Calculate the sun's declination
func sunDeclination(jc float64) float64 {
	e := obliquityCorrection(jc)
	lambd := sunApparentLongitude(jc)

	sint := math.Sin(radians(e)) * math.Sin(radians(lambd))
	return degrees(math.Asin(sint))
}

func obliquityFactor(jc float64) float64 {
	epsilon := obliquityCorrection(jc)
	y := math.Tan(radians(epsilon) / 2.0)
	return y * y
}

func equationOfTime(jc float64) float64 {
	l0 := sunMeanLongitude(jc)
	e := earthOrbitEccentricity(jc)
	m := sunMeanAnomaly(jc)

	y := obliquityFactor(jc)

	sin2l0 := math.Sin(2.0 * radians(l0))
	sinm := math.Sin(radians(m))
	cos2l0 := math.Cos(2.0 * radians(l0))
	sin4l0 := math.Sin(4.0 * radians(l0))
	sin2m := math.Sin(2.0 * radians(m))

	equation := y*sin2l0 - 2.0*e*sinm + 4.0*e*y*sinm*cos2l0 - 0.5*y*y*sin4l0 - 1.25*e*e*sin2m

	return degrees(equation) * 4.0
}

// hourAngle returns the signed hour angle in radians for a corrected zenith in degrees.
func hourAngle(latitude, declination, zenith, correction float64, direction SunDirection) (float64, error) {
	latitudeRad := radians(latitude)
	declinationRad := radians(declination)
	zenithRad := radians(zenith + correction)

	h := (math.Cos(zenithRad) - math.Sin(latitudeRad)*math.Sin(declinationRad)) / (math.Cos(latitudeRad) * math.Cos(declinationRad))

	// h is the cosine of the hour angle. Outside [-1, 1], the required
	// altitude is above the daily maximum or below the daily minimum.
	if zenith == horizonZenith {
		if h > 1 {
			return 0, ErrAlwaysBelow
		}
		if h < -1 {
			return 0, ErrAlwaysAbove
		}
	}
	hourAngle := math.Acos(h)
	if math.IsNaN(hourAngle) {
		return 0, ErrElevationNotReached
	}
	if direction == SunDirectionSetting {
		hourAngle = -hourAngle
	}
	return hourAngle, nil
}

// Calculate the degrees of refraction of the sun due to the sun's elevation.
func refractionAtZenith(zenith float64) float64 {

	elevation := 90 - zenith
	if elevation >= 85.0 {
		return 0
	}

	refractionCorrection := 0.0
	te := math.Tan(radians(elevation))
	if elevation > 5.0 {
		refractionCorrection = (58.1/te - 0.07/(te*te*te) + 0.000086/(te*te*te*te*te))
	} else if elevation > -0.575 {
		step1 := -12.79 + elevation*0.711
		step2 := 103.4 + elevation*step1
		step3 := -518.2 + elevation*step2
		refractionCorrection = 1735.0 + elevation*step3
	} else {
		refractionCorrection = -20.774 / te
	}
	refractionCorrection = refractionCorrection / 3600.0

	return refractionCorrection
}

type transitOptions struct {
	utcDay    bool
	geometric bool
}

// Limit latitude near the poles where the hour angle becomes singular.
func solarLatitude(latitude float64) float64 {
	return max(-89.8, min(89.8, latitude))
}

const minutesPerDay = 24 * 60

// If utcDay is set, a time
// before the start of the UTC day is moved to the next day, like in the Python original.
// Otherwise, the transit of the solar day at the observer's longitude is returned.
func solarTransit(observer Observer, date time.Time, zenith float64, direction SunDirection, options transitOptions) (time.Time, error) {
	latitude := solarLatitude(observer.Latitude)

	correction := horizonDip(observer.Elevation)
	if !options.geometric {
		correction += refractionAtZenith(zenith + correction)
	}

	jd := julianMidnight(date)
	adjustment := 0.0
	timeUTC := 0.0

	for i := 0; i < 2; i++ {
		jc := julianCentury(jd + adjustment)
		solarDec := sunDeclination(jc)

		angle, err := hourAngle(latitude, solarDec, zenith, correction, direction)
		if err != nil {
			return time.Time{}, err
		}

		delta := -observer.Longitude - degrees(angle)
		offset := delta*4.0 - equationOfTime(jc)
		if options.utcDay && offset < -minutesPerDay/2 {
			offset += minutesPerDay
		}

		timeUTC = minutesPerDay/2 + offset
		adjustment = timeUTC / minutesPerDay
	}

	return utcOffsetOnDate(date, minutesToDuration(timeUTC)), nil
}

// sameCalendarDay reports whether t falls on the same calendar day as date,
// in date's location.
func sameCalendarDay(t, date time.Time) bool {
	ty, tm, td := t.In(date.Location()).Date()
	dy, dm, dd := date.Date()
	return ty == dy && tm == dm && td == dd
}

// transitOnDate retries on the adjacent UTC day when the event falls
// outside the requested local date.
func transitOnDate(observer Observer, date time.Time, zenith float64, direction SunDirection, event string, refraction Refraction) (time.Time, error) {
	options := transitOptions{utcDay: true, geometric: refraction == Geometric}
	t, err := solarTransit(observer, date, zenith, direction, options)
	if err != nil {
		return time.Time{}, err
	}
	if sameCalendarDay(t, date) {
		return t, nil
	}

	adjacent := date.AddDate(0, 0, -1)
	if t.Before(date) {
		adjacent = date.AddDate(0, 0, 1)
	}
	t, err = solarTransit(observer, adjacent, zenith, direction, options)
	if err != nil {
		return time.Time{}, err
	}
	if !sameCalendarDay(t, date) {
		return time.Time{}, fmt.Errorf("unable to find a %s time on the date specified", event)
	}
	return t, nil
}

// periodOnDate calculates the start and end time of the period in which the sun
// moves between nightZenith and dayZenith. The transit of dayZenith falls on the
// requested date, the one of nightZenith belongs to the same rise or set of the sun
// and can be on the adjacent day. event is used in the error message.
func periodOnDate(observer Observer, date time.Time, nightZenith, dayZenith float64, direction SunDirection, event string) (time.Time, time.Time, error) {
	var firstErr error

	// The solar day can differ from the calendar day in date's location.
	for _, days := range []int{0, -1, 1} {
		solarDay := date.AddDate(0, 0, days)

		day, err := solarTransit(observer, solarDay, dayZenith, direction, transitOptions{})
		if err != nil {
			if firstErr == nil {
				firstErr = err
			}
			continue
		}
		if !sameCalendarDay(day, date) {
			continue
		}

		night, err := solarTransit(observer, solarDay, nightZenith, direction, transitOptions{})
		if err != nil {
			return time.Time{}, time.Time{}, err
		}
		if direction == SunDirectionRising {
			return night, day, nil
		}
		return day, night, nil
	}

	if firstErr != nil {
		return time.Time{}, time.Time{}, firstErr
	}
	return time.Time{}, time.Time{}, fmt.Errorf("unable to find a %s time on the date specified", event)
}
