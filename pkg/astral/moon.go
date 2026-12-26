package astral

import (
	"fmt"
	"math"
	"time"
)

// Phase is a lunar phase on a cyclic scale from 0 to 1 (exclusive).
type Phase float64

// MoonPhase returns the approximate lunar phase at the given instant on a
// cyclic scale from 0 to 1 (exclusive). New moon is 0, first quarter is 0.25,
// full moon is 0.5 and last quarter is 0.75.
func MoonPhase(date time.Time) Phase {
	jd := JulianDay(date)
	days := jd - 2382148
	deltaT := days * days / (41048480 * 86400)
	t := julianCentury(jd + deltaT)
	t2 := t * t
	t3 := t2 * t
	meanElongation := radians(normalizeDegrees(297.85 + 445267.1115*t - 0.00163*t2 + t3/545868))
	sunAnomaly := radians(normalizeDegrees(357.53 + 35999.0503*t))
	moonAnomaly := radians(normalizeDegrees(134.96 + 477198.8676*t + 0.008997*t2 + t3/69699))
	elongation := degrees(meanElongation) + 6.29*math.Sin(moonAnomaly)
	elongation -= 2.10 * math.Sin(sunAnomaly)
	elongation += 1.27 * math.Sin(2*meanElongation-moonAnomaly)
	elongation += 0.66 * math.Sin(2*meanElongation)
	return Phase(normalizeDegrees(elongation) / 360)
}

// String returns the nearest of eight equally spaced phases.
func (p Phase) String() string {
	x := float64(p)
	if math.IsNaN(x) || x < 0 || x >= 1 {
		return fmt.Sprintf("Phase(%v)", x)
	}

	names := [...]string{
		"New Moon", "Waxing Crescent", "First Quarter", "Waxing Gibbous",
		"Full Moon", "Waning Gibbous", "Last Quarter", "Waning Crescent",
	}
	const width = 1.0 / float64(len(names))
	index := int(math.Round(x / width))
	return names[index%len(names)]
}

// MoonPosition returns the Moon's geometric position at the supplied instant,
// including parallax and excluding atmospheric refraction.
func (o Observer) MoonPosition(at time.Time) Position {
	return o.moonPosition(at).Position
}

// Moonrise returns the first time the Moon's upper limb rises above the
// horizon on date in date's location, or ErrNoMoonrise.
func (o Observer) Moonrise(date time.Time) (time.Time, error) {
	return o.moonEvent(date, Rising)
}

// Moonset returns the first time the Moon's upper limb sets below the
// horizon on date in date's location, or ErrNoMoonset.
func (o Observer) Moonset(date time.Time) (time.Time, error) {
	return o.moonEvent(date, Setting)
}
