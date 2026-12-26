package astral

import "math"

// Position describes a body's center in the observer's horizontal coordinates.
type Position struct {
	Azimuth   float64 // Degrees clockwise from north, in [0, 360).
	Elevation float64 // Degrees above the horizontal; negative below it.
}

// Zenith returns the angle in degrees from directly overhead.
func (p Position) Zenith() float64 {
	return 90 - p.Elevation
}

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

// horizontalComponents projects a unit vector onto the observer's local axes.
// Latitude is in degrees; declination and hour angle are in radians.
func horizontalComponents(latitude, declination, hourAngle float64) (east, north, up float64) {
	sinLat, cosLat := math.Sincos(radians(latitude))
	sinDec, cosDec := math.Sincos(declination)
	sinHour, cosHour := math.Sincos(hourAngle)
	east = -cosDec * sinHour
	north = cosLat*sinDec - sinLat*cosDec*cosHour
	up = sinLat*sinDec + cosLat*cosDec*cosHour
	return east, north, up
}
