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
			check := func(body string, p, localPosition Position) {
				t.Helper()
				if p != localPosition || !(p.Azimuth >= 0 && p.Azimuth < 360 && math.Abs(p.Elevation) <= 90) {
					t.Errorf("%s at %v latitude %v: UTC %+v, local %+v", body, at, lat, p, localPosition)
				}
			}
			check("Sun", o.SunPosition(at, Apparent), o.SunPosition(local, Apparent))
			check("Moon", o.MoonPosition(at), o.MoonPosition(local))
		}
	}
}

func TestElevationRoundTrip(t *testing.T) {
	date := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)
	o := Observer{Latitude: 52, Elevation: 2000}
	for _, refraction := range []Refraction{Geometric, Apparent} {
		for _, direction := range []Direction{Rising, Setting} {
			for _, target := range []float64{Civil, 0, 30} {
				at, err := o.TimeAtElevation(date, target, direction, refraction)
				if err != nil {
					t.Fatal(err)
				}
				almostEqualFloat(t, o.SunPosition(at, refraction).Elevation, target, 0.00001)
			}
		}
	}
	dawn, err := o.Dawn(date, Civil)
	if err != nil {
		t.Fatal(err)
	}
	twilight, err := o.Twilight(date, Rising)
	if err != nil || !twilight.Start.Equal(dawn) {
		t.Fatalf("dawn %v, twilight %+v: %v", dawn, twilight, err)
	}
}

func TestEventInvariants(t *testing.T) {
	for month := time.January; month <= time.December; month++ {
		date := time.Date(2026, month, 15, 12, 0, 0, 0, time.FixedZone("UTC-8", -8*3600))
		for _, direction := range []Direction{Rising, Setting} {
			span, err := london.GoldenHour(date, direction)
			start, end := span.Start, span.End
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
		rise, err := london.Moonrise(date)
		check(rise, err, ErrNoMoonrise)
		set, err := london.Moonset(date)
		check(set, err, ErrNoMoonset)
	}
}

func BenchmarkGoldenHour(b *testing.B) {
	at := time.Date(2026, 3, 20, 12, 0, 0, 0, time.UTC)
	for b.Loop() {
		london.GoldenHour(at, Rising)
	}
}

func BenchmarkSunrise(b *testing.B) {
	at := time.Date(2026, 3, 20, 12, 0, 0, 0, time.UTC)
	for b.Loop() {
		london.Sunrise(at)
	}
}

func BenchmarkSunPosition(b *testing.B) {
	at := time.Date(2026, 3, 20, 12, 0, 0, 0, time.UTC)
	for b.Loop() {
		london.SunPosition(at, Apparent)
	}
}

func BenchmarkMoonrise(b *testing.B) {
	at := time.Date(2026, 3, 20, 12, 0, 0, 0, time.UTC)
	for b.Loop() {
		london.Moonrise(at)
	}
}

func BenchmarkMoonPosition(b *testing.B) {
	at := time.Date(2026, 3, 20, 12, 0, 0, 0, time.UTC)
	for b.Loop() {
		london.MoonPosition(at)
	}
}

func TestTwilightMatchesSunriseNearPolarNight(t *testing.T) {
	o := Observer{Latitude: 68.5, Longitude: 177.51}
	date := time.Date(2025, 12, 4, 12, 0, 0, 0, time.FixedZone("UTC+12", 12*3600))
	sunrise, err := o.Sunrise(date)
	if err != nil {
		t.Fatal(err)
	}
	twilight, err := o.Twilight(date, Rising)
	if err != nil || !twilight.End.Equal(sunrise) || !sameCalendarDay(sunrise, date) {
		t.Fatalf("sunrise %v, twilight %+v: %v", sunrise, twilight, err)
	}
}

func TestDirection(t *testing.T) {
	date := time.Date(2025, 3, 1, 0, 0, 0, 0, time.UTC)
	var direction Direction
	golden, err := london.GoldenHour(date, direction)
	if err != nil || golden.Duration() <= 0 || !golden.End.Before(london.Noon(date)) {
		t.Fatalf("zero direction: %+v, %v", golden, err)
	}
	if _, err := london.GoldenHour(date, 2); err == nil {
		t.Fatal("accepted invalid direction")
	}
}

func TestInvalidElevation(t *testing.T) {
	for _, elevation := range []float64{-91, 91, 166, 186, math.NaN(), math.Inf(1)} {
		if _, err := london.TimeAtElevation(time.Time{}, elevation, Rising, Apparent); err == nil {
			t.Errorf("accepted elevation %v", elevation)
		}
	}
}

func TestObserverValidation(t *testing.T) {
	valid := Observer{Latitude: -90, Longitude: 180, Elevation: -430}
	if err := valid.Validate(); err != nil {
		t.Fatal(err)
	}
	for _, o := range []Observer{{Latitude: 91}, {Latitude: math.NaN()}, {Longitude: -181}, {Longitude: math.NaN()}, {Elevation: math.Inf(-1)}, {Elevation: math.NaN()}} {
		if o.Validate() == nil {
			t.Errorf("accepted %+v", o)
		}
		if _, err := o.Sunrise(time.Time{}); err == nil {
			t.Errorf("sunrise accepted %+v", o)
		}
		if _, err := o.Moonrise(time.Time{}); err == nil {
			t.Errorf("moonrise accepted %+v", o)
		}
	}
}

func TestSunAzimuthNearZenith(t *testing.T) {
	at := time.Date(2026, 3, 20, 12, 0, 0, 0, time.UTC)
	jc := julianCentury(JulianDay(at))
	o := Observer{Latitude: sunDeclination(jc), Longitude: -equationOfTime(jc) / 4}
	o.Longitude -= 0.01
	almostEqualFloat(t, o.SunPosition(at, Geometric).Azimuth, 90, 0.01)
	o.Longitude += 0.02
	almostEqualFloat(t, o.SunPosition(at, Geometric).Azimuth, 270, 0.01)
}
