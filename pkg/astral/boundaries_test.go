package astral

import (
	"errors"
	"math"
	"testing"
	"time"
)

func TestLocalSolarDay(t *testing.T) {
	for zone, longitude := range map[string]float64{
		"Pacific/Kiritimati": -157.4,
		"Pacific/Pago_Pago":  -170.7,
		"America/Sao_Paulo":  -46.6, // DST skipped midnight on this date.
	} {
		loc, err := time.LoadLocation(zone)
		if err != nil {
			t.Fatal(err)
		}
		date := time.Date(2018, 11, 4, 12, 0, 0, 0, loc)
		o := Observer{Longitude: longitude}
		if noon := o.Noon(date); noon.Sub(date).Abs() > 2*time.Hour {
			t.Errorf("%s noon: %v", zone, noon)
		}
		if midnight := o.Midnight(date); midnight.Sub(date.Add(-12*time.Hour)).Abs() > 2*time.Hour {
			t.Errorf("%s midnight: %v", zone, midnight)
		}
	}
}

func TestRepeatedMidnight(t *testing.T) {
	loc, err := time.LoadLocation("America/Havana")
	if err != nil {
		t.Fatal(err)
	}
	date := time.Date(2020, 11, 1, 12, 0, 0, 0, loc)
	day := localDay(date)
	if day.Duration() != 25*time.Hour || day.Start.Hour() != 0 || day.Start.Add(time.Hour).Hour() != 0 {
		t.Fatalf("unexpected day: %+v", day)
	}
}

func TestSkippedMidnight(t *testing.T) {
	loc, err := time.LoadLocation("America/Sao_Paulo")
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		year, day int
		longitude float64
		event     func(Observer, time.Time) (time.Time, error)
		missing   error
	}{
		{2008, 19, -53, Observer.Moonrise, ErrNoMoonrise},
		{2012, 21, -51, Observer.Moonset, ErrNoMoonset},
	} {
		date := time.Date(tc.year, 10, tc.day, 12, 0, 0, 0, loc)
		day := localDay(date)
		if day.Start.Hour() != 1 || day.Duration() != 23*time.Hour {
			t.Fatalf("unexpected day: %+v", day)
		}
		at, err := tc.event(Observer{Latitude: -23, Longitude: tc.longitude}, date)
		if err != tc.missing || !errors.Is(err, ErrNoEvent) || !at.IsZero() {
			t.Errorf("%v: got %v, %v; want %v", date, at, err, tc.missing)
		}
	}
}

func TestPolarTransition(t *testing.T) {
	loc, err := time.LoadLocation("Europe/Oslo")
	if err != nil {
		t.Fatal(err)
	}
	date := time.Date(2026, 5, 17, 12, 0, 0, 0, loc)
	o := Observer{Latitude: 69.65, Longitude: 18.96}
	if _, err := o.Sunrise(date); err != nil {
		t.Fatal(err)
	}
	if _, err := o.Sunset(date); err != ErrNoEvent {
		t.Errorf("sunset: got %v, want ErrNoEvent", err)
	}
	if _, err := o.Daylight(date.AddDate(0, 0, 1)); err != ErrAlwaysAbove {
		t.Errorf("daylight should stop searching after the next date: %v", err)
	}
}

func TestSolarTargets(t *testing.T) {
	date := time.Date(2026, 12, 21, 12, 0, 0, 0, time.UTC)
	o := Observer{Latitude: 78}
	for _, crossing := range []func(time.Time, float64) (time.Time, error){o.Dawn, o.Dusk} {
		for _, invalid := range []float64{1, -91, math.NaN(), math.Inf(-1), math.Inf(1)} {
			if _, err := crossing(date, invalid); err == nil || errors.Is(err, ErrElevationNotReached) {
				t.Errorf("accepted %v", invalid)
			}
		}
	}
	if _, err := o.TimeAtElevation(date, horizonElevation, Rising, Apparent); !errors.Is(err, ErrElevationNotReached) {
		t.Fatal(err)
	}
}

func TestPolarAndFractionalPosition(t *testing.T) {
	at := time.Date(2026, 6, 21, 6, 0, 0, 0, time.UTC)
	for _, lat := range []float64{-90, 90} {
		o := Observer{Latitude: lat}
		a := o.SunPosition(at, Geometric)
		o.Longitude = 90
		if math.Abs(a.Elevation-o.SunPosition(at, Geometric).Elevation) > 1e-10 {
			t.Fatal("longitude changed polar elevation")
		}
	}
	o := Observer{}
	delta := o.SunPosition(at.Add(time.Second/2), Geometric).Elevation - o.SunPosition(at, Geometric).Elevation
	if delta < 0.001 || delta > 0.003 {
		t.Errorf("half-second change: %v", delta)
	}
}

func FuzzSolarPosition(f *testing.F) {
	f.Add(52.52, 13.405)
	f.Add(-90.0, 180.0)
	f.Fuzz(func(t *testing.T, lat, lon float64) {
		o := Observer{Latitude: lat, Longitude: lon}
		if o.Validate() != nil {
			t.Skip()
		}
		p := o.SunPosition(time.Unix(1700000000, 0), Geometric)
		if !(p.Azimuth >= 0 && p.Azimuth < 360 && math.Abs(p.Elevation) <= 90) {
			t.Fatal(p)
		}
	})
}
