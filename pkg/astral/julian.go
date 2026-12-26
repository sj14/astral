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
