package astral

import (
	"errors"
	"fmt"
	"math"
	"time"
)

// MoonPhase returns the approximate lunar phase at the given instant on a
// cyclic scale from 0 to 28 (exclusive). New moon is 0, first quarter is 7,
// full moon is 14 and last quarter is 21.
func MoonPhase(date time.Time) float64 {
	jd := JulianDay(date)
	DT := math.Pow((jd-2382148), 2) / (41048480 * 86400)
	T := (jd + DT - 2451545.0) / 36525
	T2 := math.Pow(T, 2)
	T3 := math.Pow(T, 3)
	D := 297.85 + (445267.1115 * T) - (0.0016300 * T2) + (T3 / 545868)
	D = radians(properAngle(D))
	M := 357.53 + (35999.0503 * T)
	M = radians(properAngle(M))
	M1 := 134.96 + (477198.8676 * T) + (0.0089970 * T2) + (T3 / 69699)
	M1 = radians(properAngle(M1))
	elong := degrees(D) + 6.29*math.Sin(M1)
	elong -= 2.10 * math.Sin(M)
	elong += 1.27 * math.Sin(2*D-M1)
	elong += 0.66 * math.Sin(2*D)
	return properAngle(elong) / 360 * 28
}

// MoonPhaseDescription returns the nearest of eight equally spaced phases.
func MoonPhaseDescription(x float64) (string, error) {
	if math.IsNaN(x) || x < 0 || x >= 28 {
		return "", fmt.Errorf("%v is out of the expected range [0, 28)", x)
	}

	names := [...]string{
		"New Moon", "Waxing Crescent", "First Quarter", "Waxing Gibbous",
		"Full Moon", "Waning Gibbous", "Last Quarter", "Waning Crescent",
	}
	const width = 28.0 / float64(len(names))
	index := int(math.Round(x / width))
	return names[index%len(names)], nil
}

// MoonAzimuth returns the Moon's bearing in degrees clockwise from north.
func MoonAzimuth(observer Observer, at time.Time) float64 {
	return moonPosition(observer, at).azimuth
}

// MoonElevation returns the geometric elevation of the Moon's center in
// degrees above the horizontal, without atmospheric refraction.
func MoonElevation(observer Observer, at time.Time) float64 {
	return moonPosition(observer, at).elevation
}

// MoonZenith returns the Moon's geometric zenith angle in degrees.
func MoonZenith(observer Observer, at time.Time) float64 {
	return 90 - MoonElevation(observer, at)
}

// ErrNoMoonrise and ErrNoMoonset indicate that the corresponding event
// does not occur on the requested calendar date.
var (
	ErrNoMoonrise = errors.New("no moonrise on the specified date")
	ErrNoMoonset  = errors.New("no moonset on the specified date")
)

// Moonrise returns the first time the Moon's upper limb rises above the
// horizon on date in date's location, or ErrNoMoonrise.
func Moonrise(observer Observer, date time.Time) (time.Time, error) {
	return moonEvent(observer, date, true)
}

// Moonset returns the first time the Moon's upper limb sets below the
// horizon on date in date's location, or ErrNoMoonset.
func Moonset(observer Observer, date time.Time) (time.Time, error) {
	return moonEvent(observer, date, false)
}
