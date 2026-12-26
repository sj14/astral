package astral

import "math"

// Observer describes a geographical observation point.
type Observer struct {
	Latitude  float64 // Degrees north, negative south.
	Longitude float64 // Degrees east, negative west.
	Elevation float64 // Metres above sea level.
}

// horizonDip returns the depression of the visible horizon in degrees.
func horizonDip(elevation float64) float64 {

	if elevation <= 0 {
		return 0
	}

	r := 6356900.0 // radius of the earth
	a1 := r
	h1 := r + elevation
	theta1 := math.Acos(a1 / h1)
	return degrees(theta1)
}
