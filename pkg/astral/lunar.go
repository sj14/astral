package astral

import (
	"errors"
	"math"
	"time"
)

// MeanSiderealTime returns local mean sidereal time in degrees [0, 360).
// Longitude is positive east of Greenwich. Use zero for Greenwich mean sidereal time.
func MeanSiderealTime(at time.Time, longitude float64) float64 {
	return meanSiderealTime(JulianDay(at), longitude)
}

// Meeus, Astronomical Algorithms, eq. 12.4.
func meanSiderealTime(jd, longitude float64) float64 {
	t := jday_to_jcentury(jd)
	greenwich := 280.46061837 + 360.98564736629*(jd-2451545) + t*t*(0.000387933-t/38710000)
	return properAngle(greenwich + longitude)
}

// lunarCoordinates returns geocentric ecliptic longitude and latitude in
// radians and distance in km. t is measured in Julian centuries from J2000 TT.
// The argument names follow Meeus, Astronomical Algorithms, chapter 47.
func lunarCoordinates(t float64) (longitude, latitude, distance float64) {
	t2 := t * t
	t3 := t2 * t
	t4 := t3 * t
	l := radians(218.3164477 + 481267.88123421*t - 0.0015786*t2 + t3/538841 - t4/65194000)
	d := radians(297.8501921 + 445267.1114034*t - 0.0018819*t2 + t3/545868 - t4/113065000)
	m := radians(357.5291092 + 35999.0502909*t - 0.0001536*t2 + t3/24490000)
	mp := radians(134.9633964 + 477198.8675055*t + 0.0087414*t2 + t3/69699 - t4/14712000)
	f := radians(93.2720950 + 483202.0175233*t - 0.0036539*t2 - t3/3526000 + t4/863310000)

	// Terms involving the Sun's mean anomaly M scale with E^|multiplier|.
	e := 1 - t*(0.002516+0.0000074*t)
	scale := func(multiplier float64) float64 {
		switch math.Abs(multiplier) {
		case 1:
			return e
		case 2:
			return e * e
		default:
			return 1
		}
	}

	var sumLon, sumLat, sumDist float64
	for _, term := range lunarLongitudeTerms {
		sin, cos := math.Sincos(term.d*d + term.m*m + term.mp*mp + term.f*f)
		factor := scale(term.m)
		sumLon += term.longitude * factor * sin
		sumDist += term.distance * factor * cos
	}
	for _, term := range lunarLatitudeTerms {
		angle := term.d*d + term.m*m + term.mp*mp + term.f*f
		sumLat += term.latitude * scale(term.m) * math.Sin(angle)
	}

	// Additional perturbations from Venus, Jupiter and Earth's flattening.
	a1 := radians(119.75 + 131.849*t)
	a2 := radians(53.09 + 479264.290*t)
	a3 := radians(313.45 + 481266.484*t)
	sumLon += 3958*math.Sin(a1) + 1962*math.Sin(l-f) + 318*math.Sin(a2)
	sumLat += -2235*math.Sin(l) + 382*math.Sin(a3) +
		175*(math.Sin(a1-f)+math.Sin(a1+f)) + 127*math.Sin(l-mp) - 115*math.Sin(l+mp)

	longitude = l + radians(sumLon/1e6)
	latitude = radians(sumLat / 1e6)
	distance = 385000.56 + sumDist/1000
	return longitude, latitude, distance
}

type lunarPosition struct {
	azimuth, elevation float64 // degrees
	distance           float64 // km from the observer
}

func moonPosition(observer Observer, at time.Time) lunarPosition {
	jd := JulianDay(at)
	// The lunar ephemeris uses terrestrial time. Approximate TT-UTC for modern dates.
	const ttOffset = 69.184 / 86400
	jde := jd + ttOffset
	t := jday_to_jcentury(jde)
	lon, lat, distance := lunarCoordinates(t)

	// Rotate from ecliptic to equatorial coordinates (Meeus, 13.3–13.4).
	sinOb, cosOb := math.Sincos(radians(mean_obliquity_of_ecliptic(t)))
	sinLon, cosLon := math.Sincos(lon)
	sinBeta, cosBeta := math.Sincos(lat)
	ra := math.Atan2(sinLon*cosOb-math.Tan(lat)*sinOb, cosLon)
	dec := math.Asin(sinBeta*cosOb + cosBeta*sinOb*sinLon)
	hourAngle := radians(meanSiderealTime(jd, observer.Longitude)) - ra

	// Project the Earth-to-Moon vector onto the observer's east, north and
	// up axes. Subtract the observer's radius to account for lunar parallax.
	const earthRadius = 6378.14 // km
	sinLat, cosLat := math.Sincos(radians(observer.Latitude))
	sinDec, cosDec := math.Sincos(dec)
	sinHour, cosHour := math.Sincos(hourAngle)
	east := -distance * cosDec * sinHour
	north := distance * (cosLat*sinDec - sinLat*cosDec*cosHour)
	up := distance*(sinLat*sinDec+cosLat*cosDec*cosHour) - earthRadius - observer.Elevation/1000
	horizontal := math.Hypot(east, north)
	return lunarPosition{
		azimuth:   properAngle(degrees(math.Atan2(east, north))),
		elevation: degrees(math.Atan2(up, horizontal)),
		distance:  math.Hypot(horizontal, up),
	}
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

func moonEvent(observer Observer, date time.Time, rising bool) (time.Time, error) {
	year, month, day := date.Date()
	start := time.Date(year, month, day, 0, 0, 0, 0, date.Location())
	end := time.Date(year, month, day+1, 0, 0, 0, 0, date.Location())
	const horizonRefraction = 34.0 / 60 // degrees
	const moonRadius = 1737.4           // km
	dip := adjust_to_horizon(observer.Elevation)
	// Orient both searches so that the requested crossing goes from negative
	// to positive. The upper limb is one angular radius above the center.
	height := func(at time.Time) float64 {
		p := moonPosition(observer, at)
		radius := degrees(math.Asin(moonRadius / p.distance))
		h := p.elevation + radius + horizonRefraction + dip
		if !rising {
			return -h
		}
		return h
	}

	// Near a grazing transit both crossings can occur in a short interval.
	// Reduce the step near the horizon, then bisect a crossing to one second.
	lo := start
	h := height(lo)
	for lo.Before(end) {
		step := 5 * time.Minute
		if math.Abs(h) < 0.1 {
			step = 30 * time.Second
		}
		hi := lo.Add(step)
		if hi.After(end) {
			hi = end
		}
		next := height(hi)
		if h <= 0 && next > 0 {
			for hi.Sub(lo) > time.Second {
				mid := lo.Add(hi.Sub(lo) / 2)
				if height(mid) > 0 {
					hi = mid
				} else {
					lo = mid
				}
			}
			return lo.Add(hi.Sub(lo) / 2), nil
		}
		lo, h = hi, next
	}
	if rising {
		return time.Time{}, ErrNoMoonrise
	}
	return time.Time{}, ErrNoMoonset
}
