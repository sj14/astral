package astral

import "time"

const julianUnixEpoch = 2440587.5

// JulianDay returns the Julian date of an instant, including the UTC day fraction.
func JulianDay(at time.Time) float64 {
	seconds := float64(at.Unix()) + float64(at.Nanosecond())/1e9
	return julianUnixEpoch + seconds/86400
}

const julianJ2000 = 2451545.0

// julianCentury returns Julian centuries since J2000.
func julianCentury(jd float64) float64 {
	return (jd - julianJ2000) / 36525
}

// MeanSiderealTime returns local mean sidereal time in degrees [0, 360).
// Longitude is positive east of Greenwich. Use zero for Greenwich mean sidereal time.
func MeanSiderealTime(at time.Time, longitude float64) float64 {
	return meanSiderealTime(JulianDay(at), longitude)
}

// Meeus, Astronomical Algorithms, eq. 12.4.
func meanSiderealTime(jd, longitude float64) float64 {
	t := julianCentury(jd)
	greenwich := 280.46061837 + 360.98564736629*(jd-julianJ2000) + t*t*(0.000387933-t/38710000)
	return normalizeDegrees(greenwich + longitude)
}
