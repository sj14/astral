package astral

import (
	"errors"
	"math"
	"time"
)

func minutesToDuration(minutes float64) time.Duration {
	return time.Duration(minutes * float64(time.Minute))
}

// Solar coordinates and atmospheric refraction follow the NOAA solar calculator.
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
	mrad := radians(sunMeanAnomaly(jc))
	sinm := math.Sin(mrad)
	sin2m := math.Sin(mrad + mrad)
	sin3m := math.Sin(mrad + mrad + mrad)

	c := sinm*(1.914602-jc*(0.004817+0.000014*jc)) + sin2m*(0.019993-0.000101*jc) + sin3m*0.000289
	return c
}

// Calculate the sun's true longitude.
func sunTrueLongitude(jc float64) float64 {
	return sunMeanLongitude(jc) + sunEquationOfCenter(jc)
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

	sin2l0, cos2l0 := math.Sincos(2.0 * radians(l0))
	sinm := math.Sin(radians(m))
	sin4l0 := math.Sin(4.0 * radians(l0))
	sin2m := math.Sin(2.0 * radians(m))

	equation := y*sin2l0 - 2.0*e*sinm + 4.0*e*y*sinm*cos2l0 - 0.5*y*y*sin4l0 - 1.25*e*e*sin2m

	return degrees(equation) * 4.0
}

func horizonError(err error) error {
	switch err {
	case errAboveTarget:
		return ErrAlwaysAbove
	case errBelowTarget:
		return ErrAlwaysBelow
	}
	return err
}

func refractionAtElevation(elevation float64) float64 {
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

func (o Observer) solarComponents(at time.Time) (east, north, up float64) {
	t := julianCentury(JulianDay(at))
	minutes := at.Sub(at.Truncate(24 * time.Hour)).Minutes()
	angle := normalizeDegrees((minutes+equationOfTime(t))/4+o.Longitude) - 180
	return horizontalComponents(o.Latitude, radians(sunDeclination(t)), radians(angle))
}

func solarElevation(east, north, up float64, refraction Refraction) float64 {
	elevation := degrees(math.Atan2(up, math.Hypot(east, north)))
	if refraction == Apparent {
		elevation += refractionAtElevation(elevation)
	}
	return elevation
}

func (o Observer) solarHeight(target float64, refraction Refraction) func(time.Time) float64 {
	return func(at time.Time) float64 {
		east, north, up := o.solarComponents(at)
		return solarElevation(east, north, up, refraction) - target
	}
}

func (o Observer) solarCrossing(date time.Time, elevation float64, direction Direction, refraction Refraction) (time.Time, error) {
	if err := o.Validate(); err != nil {
		return time.Time{}, err
	}
	return findCrossing(localDay(date), direction, o.solarHeight(elevation, refraction))
}

func (o Observer) horizonCrossing(date time.Time, direction Direction) (time.Time, error) {
	// Keep the standard upper-limb correction separate from center elevations.
	limb := horizonElevation - horizonDip(o.Elevation)
	at, err := o.solarCrossing(date, limb-refractionAtElevation(limb), direction, Geometric)
	return at, horizonError(err)
}

// Use UTC calendar labels for the search so DST cannot skip a candidate.
func (o Observer) solarDay(date time.Time) (time.Time, time.Time) {
	y, m, d := date.Date()
	day := time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
	noonAt := func(day time.Time) time.Time {
		return o.transit(day.Add(12 * time.Hour)).In(date.Location())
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

// Evaluate the equation of time at the estimated transit itself.
func (o Observer) transit(utc time.Time) time.Time {
	mean := utc.Add(minutesToDuration(-4 * o.Longitude))
	at := mean
	for range 2 {
		at = mean.Add(-minutesToDuration(equationOfTime(julianCentury(JulianDay(at)))))
	}
	return at.Round(time.Second)
}

func (o Observer) twilightCrossing(date time.Time, elevation float64, direction Direction) (time.Time, error) {
	if math.IsNaN(elevation) || elevation < -90 || elevation > 0 {
		return time.Time{}, errors.New("twilight elevation must be between -90 and 0 degrees")
	}
	return o.TimeAtElevation(date, elevation, direction, Apparent)
}
