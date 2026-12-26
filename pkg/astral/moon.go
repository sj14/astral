package astral

import (
	"fmt"
	"math"
	"time"
)

func properAngle(value float64) float64 {
	if value > 0.0 {
		value /= 360.0
		return (value - math.Floor(value)) * 360.0
	}

	tmp := math.Ceil(math.Abs(value / 360.0))
	return value + tmp*360.0
}

// MoonPhase returns the approximate lunar phase at the given instant on a
// cyclic scale from 0 to 28 (exclusive). New moon is 0, first quarter is 7,
// full moon is 14 and last quarter is 21.
func MoonPhase(date time.Time) float64 {
	date = date.UTC()
	sinceMidnight := date.Sub(date.Truncate(24 * time.Hour))
	jd := julianday(date) + sinceMidnight.Hours()/24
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
