package astral

import "math"

func degrees(rad float64) float64 {
	return rad * (180 / math.Pi)
}

func radians(deg float64) float64 {
	return deg * (math.Pi / 180)
}

func properAngle(value float64) float64 {
	if value > 0.0 {
		value /= 360.0
		return (value - math.Floor(value)) * 360.0
	}

	tmp := math.Ceil(math.Abs(value / 360.0))
	return value + tmp*360.0
}
