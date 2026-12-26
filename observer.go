package astral

import (
	"errors"
	"math"
)

// Observer describes a geographical observation point.
type Observer struct {
	Latitude  float64 // Degrees north, negative south.
	Longitude float64 // Degrees east, negative west.
	Elevation float64 // Metres above sea level.
}

// Validate checks geographic bounds and rejects non-finite values.
// Call it before using position, noon or midnight methods with untrusted input.
func (o Observer) Validate() error {
	if math.IsNaN(o.Latitude) || math.Abs(o.Latitude) > 90 {
		return errors.New("latitude must be between -90 and 90 degrees")
	}
	if math.IsNaN(o.Longitude) || math.Abs(o.Longitude) > 180 {
		return errors.New("longitude must be between -180 and 180 degrees")
	}
	if math.IsNaN(o.Elevation) || math.IsInf(o.Elevation, 0) {
		return errors.New("elevation must be finite")
	}
	return nil
}

// horizonDip returns the depression of the visible horizon in degrees.
func horizonDip(elevation float64) float64 {
	if elevation <= 0 {
		return 0
	}

	const earthRadius = 6356900 // metres
	return degrees(math.Acos(earthRadius / (earthRadius + elevation)))
}
