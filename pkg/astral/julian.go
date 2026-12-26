package astral

import (
	"math"
	"time"
)

// JulianDay returns the Julian date of an instant, including the UTC day fraction.
func JulianDay(at time.Time) float64 {
	at = at.UTC()
	return julianMidnight(at) + at.Sub(at.Truncate(24*time.Hour)).Hours()/24
}

// julianMidnight returns the Julian date at 00:00 UTC on the supplied calendar date.
func julianMidnight(date time.Time) float64 {
	var (
		y = float64(date.Year())
		m = float64(date.Month())
		d = float64(date.Day())
	)

	if m <= 2 {
		y -= 1
		m += 12
	}

	a := math.Floor(y / 100)
	b := 2 - a + math.Floor(a/4)
	jd := math.Floor(365.25*(y+4716)) + math.Floor(30.6001*(m+1)) + d + b - 1524.5

	return jd
}

const julianJ2000 = 2451545.0

// julianCentury returns Julian centuries since J2000.
func julianCentury(jd float64) float64 {
	return (jd - julianJ2000) / 36525
}
