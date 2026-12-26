package astral

import (
	"errors"
	"fmt"
	"math"
	"time"
)

// Phase is a lunar phase on a cyclic scale from 0 to 28 (exclusive).
type Phase float64

// MoonPhase returns the approximate lunar phase at the given instant on a
// cyclic scale from 0 to 28 (exclusive). New moon is 0, first quarter is 7,
// full moon is 14 and last quarter is 21.
func MoonPhase(date time.Time) Phase {
	jd := JulianDay(date)
	days := jd - 2382148
	deltaT := days * days / (41048480 * 86400)
	t := julianCentury(jd + deltaT)
	t2 := t * t
	t3 := t2 * t
	meanElongation := radians(properAngle(297.85 + 445267.1115*t - 0.00163*t2 + t3/545868))
	sunAnomaly := radians(properAngle(357.53 + 35999.0503*t))
	moonAnomaly := radians(properAngle(134.96 + 477198.8676*t + 0.008997*t2 + t3/69699))
	elongation := degrees(meanElongation) + 6.29*math.Sin(moonAnomaly)
	elongation -= 2.10 * math.Sin(sunAnomaly)
	elongation += 1.27 * math.Sin(2*meanElongation-moonAnomaly)
	elongation += 0.66 * math.Sin(2*meanElongation)
	return Phase(properAngle(elongation) / 360 * 28)
}

// String returns the nearest of eight equally spaced phases.
func (p Phase) String() string {
	x := float64(p)
	if math.IsNaN(x) || x < 0 || x >= 28 {
		return fmt.Sprintf("Phase(%v)", x)
	}

	names := [...]string{
		"New Moon", "Waxing Crescent", "First Quarter", "Waxing Gibbous",
		"Full Moon", "Waning Gibbous", "Last Quarter", "Waning Crescent",
	}
	const width = 28.0 / float64(len(names))
	index := int(math.Round(x / width))
	return names[index%len(names)]
}

// MoonPosition returns the Moon's geometric position at the supplied instant,
// including parallax and excluding atmospheric refraction.
func (observer Observer) MoonPosition(at time.Time) Position {
	return observer.moonPosition(at).Position
}

// ErrNoMoonrise and ErrNoMoonset indicate that the corresponding event
// does not occur on the requested calendar date.
var (
	ErrNoMoonrise = errors.New("no moonrise on the specified date")
	ErrNoMoonset  = errors.New("no moonset on the specified date")
)

// Moonrise returns the first time the Moon's upper limb rises above the
// horizon on date in date's location, or ErrNoMoonrise.
func (observer Observer) Moonrise(date time.Time) (time.Time, error) {
	return observer.moonEvent(date, Rising)
}

// Moonset returns the first time the Moon's upper limb sets below the
// horizon on date in date's location, or ErrNoMoonset.
func (observer Observer) Moonset(date time.Time) (time.Time, error) {
	return observer.moonEvent(date, Setting)
}
