package astral

import (
	"errors"
	"math"
	"time"

	"github.com/soniakeys/meeus/v3/coord"
	"github.com/soniakeys/meeus/v3/moonposition"
	"github.com/soniakeys/meeus/v3/nutation"
	"github.com/soniakeys/meeus/v3/sidereal"
)

// MeanSiderealTime returns local mean sidereal time in degrees [0, 360).
// Longitude is positive east of Greenwich. Use zero for Greenwich mean sidereal time.
func MeanSiderealTime(at time.Time, longitude float64) float64 {
	return properAngle(sidereal.Mean(JulianDay(at)).Angle().Deg() + longitude)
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
	lon, lat, distance := moonposition.Position(jde)
	sinOb, cosOb := nutation.MeanObliquity(jde).Sincos()
	ra, dec := coord.EclToEq(lon, lat, sinOb, cosOb)
	hourAngle := sidereal.Mean(jd).Rad() + radians(observer.Longitude) - ra.Rad()

	// Project the Earth-to-Moon vector onto the observer's east, north and
	// up axes. Subtract the observer's radius to account for lunar parallax.
	const earthRadius = 6378.14 // km
	sinLat, cosLat := math.Sincos(radians(observer.Latitude))
	sinDec, cosDec := dec.Sincos()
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
