package astral

import (
	"math"
	"testing"
	"time"
)

func TestLunarCoordinates(t *testing.T) {
	// Meeus, Astronomical Algorithms, example 47.a: 1992 April 12, 0h TT.
	lon, lat, distance := lunarCoordinates(julianCentury(2448724.5))
	almostEqualFloat(t, normalizeDegrees(degrees(lon)), 133.162655, 0.000001)
	almostEqualFloat(t, degrees(lat), -3.229126, 0.000001)
	almostEqualFloat(t, distance, 368409.7, 0.1)
}

func TestLunarEvents(t *testing.T) {
	// US Naval Observatory, Complete Sun and Moon Data for One Day:
	// https://aa.usno.navy.mil/data/RS_OneDay (rounded to minutes).
	for _, tc := range []struct {
		zone, date string
		lat, lon   float64
		rise, set  string
	}{
		{"UTC", "2024-04-08", 51.48, 0, "05:15", "18:41"},
		{"Australia/Sydney", "2024-04-08", -33.87, 151.21, "05:12", "17:20"},
		{"Europe/Oslo", "2024-04-08", 69.65, 18.96, "05:38", "20:10"},
		{"America/New_York", "2024-03-10", 40.71, -74, "07:34", "19:34"},
		{"America/New_York", "2024-11-03", 40.71, -74, "08:45", "17:45"},
	} {
		t.Run(tc.zone+"/"+tc.date, func(t *testing.T) {
			loc, err := time.LoadLocation(tc.zone)
			if err != nil {
				t.Fatal(err)
			}
			parse := func(clock string) time.Time {
				at, err := time.ParseInLocation("2006-01-02 15:04", tc.date+" "+clock, loc)
				if err != nil {
					t.Fatal(err)
				}
				return at
			}
			observer := Observer{Latitude: tc.lat, Longitude: tc.lon}
			date := parse("23:59")
			rise, err := observer.Moonrise(date)
			if err != nil {
				t.Fatal(err)
			}
			set, err := observer.Moonset(date)
			if err != nil {
				t.Fatal(err)
			}
			if rise.Location() != loc || set.Location() != loc {
				t.Fatal("wrong event location")
			}
			almostEqualTime(t, rise, parse(tc.rise), time.Minute)
			almostEqualTime(t, set, parse(tc.set), time.Minute)
		})
	}
}

func TestMissingMoonEvents(t *testing.T) {
	date := time.Date(2024, 3, 30, 0, 0, 0, 0, time.UTC)
	greenwich := Observer{Latitude: 51.48}
	if rise, err := greenwich.Moonrise(date); err != ErrNoMoonrise || !rise.IsZero() {
		t.Errorf("moonrise: %v, %v", rise, err)
	}
	set, err := greenwich.Moonset(date)
	if err != nil {
		t.Fatal(err)
	}
	almostEqualTime(t, set, date.Add(7*time.Hour+14*time.Minute), time.Minute)
	if set, err := (Observer{Latitude: 90}).Moonset(date); err != ErrNoMoonset || !set.IsZero() {
		t.Errorf("moonset: %v, %v", set, err)
	}
}

func TestMoonEventsAtElevation(t *testing.T) {
	date := time.Date(2024, 4, 8, 0, 0, 0, 0, time.UTC)
	sea := Observer{Latitude: 51.48}
	hill := sea
	hill.Elevation = 500
	for name, event := range map[string]func(Observer, time.Time) (time.Time, error){
		"rise": Observer.Moonrise,
		"set":  Observer.Moonset,
	} {
		low, err := event(sea, date)
		if err != nil {
			t.Fatal(err)
		}
		high, err := event(hill, date)
		if err != nil {
			t.Fatal(err)
		}
		if name == "rise" && !high.Before(low) || name == "set" && !high.After(low) {
			t.Errorf("%s at sea level %v, on hill %v", name, low, high)
		}
	}
}

func TestMoonPosition(t *testing.T) {
	// JPL Horizons, Moon (301), Greenwich (0 E, 51.48 N), airless AZ/EL.
	at := time.Date(2024, 4, 8, 12, 0, 0, 0, time.UTC)
	observer := Observer{Latitude: 51.48}
	position := observer.MoonPosition(at)
	for name, pair := range map[string][2]float64{
		"azimuth":   {position.Azimuth, 184.213379},
		"elevation": {position.Elevation, 43.778549},
		"zenith":    {position.Zenith(), 90 - 43.778549},
	} {
		if !(math.Abs(pair[0]-pair[1]) < 0.02) {
			t.Errorf("%s = %v, want %v", name, pair[0], pair[1])
		}
	}
}

func TestJ2000(t *testing.T) {
	at := time.Date(2000, 1, 1, 14, 0, 0, 0, time.FixedZone("east", 7200))
	if got := JulianDay(at); got != 2451545 {
		t.Errorf("JulianDay = %v", got)
	}
	if got := MeanSiderealTime(at, 90); math.Abs(got-10.460618) > 0.00001 {
		t.Errorf("sidereal time = %v", got)
	}
}
