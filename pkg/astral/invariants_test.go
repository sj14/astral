package astral

import (
	"errors"
	"math"
	"testing"
	"time"
)

func TestPositionInvariants(t *testing.T) {
	zone := time.FixedZone("UTC+14", 14*3600)
	for _, lat := range []float64{-90, -45, 0, 45, 90} {
		o := Observer{Latitude: lat, Longitude: 170}
		for hour := 0; hour < 24; hour++ {
			at := time.Date(2026, 3, 20, hour, 0, 0, 0, time.UTC)
			local := at.In(zone)
			check := func(body string, z, az, el, localAz float64) {
				t.Helper()
				if !(az >= 0 && az < 360 && az == localAz && math.Abs(z+el-90) < 1e-10) {
					t.Errorf("%s at %v latitude %v: zenith %v, elevation %v, bearings %v/%v", body, at, lat, z, el, az, localAz)
				}
			}
			check("Sun", Zenith(o, at, Apparent), Azimuth(o, at), Elevation(o, local, Apparent), Azimuth(o, local))
			check("Moon", MoonZenith(o, at), MoonAzimuth(o, at), MoonElevation(o, local), MoonAzimuth(o, local))
		}
	}
}

func TestEventInvariants(t *testing.T) {
	for month := time.January; month <= time.December; month++ {
		date := time.Date(2026, month, 15, 12, 0, 0, 0, time.FixedZone("UTC-8", -8*3600))
		for _, direction := range []SunDirection{SunDirectionRising, SunDirectionSetting} {
			start, end, err := GoldenHour(london, date, direction)
			if err != nil || !start.Before(end) {
				t.Errorf("golden hour on %v: %v to %v: %v", date, start, end, err)
			}
		}
		check := func(at time.Time, err, missing error) {
			t.Helper()
			if errors.Is(err, missing) {
				return
			}
			if err != nil || !sameCalendarDay(at, date) {
				t.Errorf("moon event on %v: %v, %v", date, at, err)
			}
		}
		rise, err := Moonrise(london, date)
		check(rise, err, ErrNoMoonrise)
		set, err := Moonset(london, date)
		check(set, err, ErrNoMoonset)
	}
}

func BenchmarkSunrise(b *testing.B) {
	at := time.Date(2026, 3, 20, 12, 0, 0, 0, time.UTC)
	for b.Loop() {
		Sunrise(london, at)
	}
}

func BenchmarkZenithAndAzimuth(b *testing.B) {
	at := time.Date(2026, 3, 20, 12, 0, 0, 0, time.UTC)
	for b.Loop() {
		ZenithAndAzimuth(london, at, Apparent)
	}
}

func BenchmarkMoonrise(b *testing.B) {
	at := time.Date(2026, 3, 20, 12, 0, 0, 0, time.UTC)
	for b.Loop() {
		Moonrise(london, at)
	}
}

func BenchmarkMoonPosition(b *testing.B) {
	at := time.Date(2026, 3, 20, 12, 0, 0, 0, time.UTC)
	for b.Loop() {
		moonPosition(london, at)
	}
}
