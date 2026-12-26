package astral

import (
	"errors"
	"math"
	"testing"
	"time"
)

func nextEvent(t *testing.T, obs Observer, dt time.Time, event func(observer Observer, date time.Time) (time.Time, error)) time.Time {
	for offset := 0; offset < 366; offset++ {
		newdate := dt.Add(time.Duration(time.Duration(offset) * 24 * time.Hour))
		ti, err := event(obs, newdate)
		if err == nil {
			return ti
		}
	}

	t.Fatalf("should not happen")
	return dt
}

func absDuration(n time.Duration) time.Duration {
	if n < 0 {
		return -n
	}
	return n
}

func diff(t1, t2 time.Time) time.Duration {
	return absDuration(t1.Sub(t2))
}

// TODO: this should probably have an own test
func almostEqualTime(t *testing.T, t1, t2 time.Time, allowedDiff time.Duration) {
	t.Helper()
	if d := diff(t1, t2); d > allowedDiff {
		t.Fatalf("diff: %q, t1 %q, t2 %q\n", d, t1, t2)
	}
}

func almostEqualFloat(t *testing.T, f1, f2, allowedDiff float64) {
	t.Helper()
	if abs := math.Abs(f1 - f2); abs > allowedDiff {
		t.Fatalf("diff: %f, f1 %f, f2 %f\n", abs, f1, f2)
	}
}

func TestNorwaySunUp(t *testing.T) {
	// """Test location in Norway where the sun doesn't set in summer."""
	june := time.Date(2019, 6, 5, 0, 0, 0, 0, time.UTC)
	obs := Observer{Latitude: 69.6, Longitude: 18.8, Elevation: 0.0}

	_, err := Sunrise(obs, june)
	if err == nil {
		t.FailNow()
	}
	_, err = Sunset(obs, june)
	if err == nil {
		t.FailNow()
	}

	// Find the next sunset and sunrise:
	nextSunrise := nextEvent(t, obs, june, Sunrise)
	nextSunset := nextEvent(t, obs, june, Sunset)

	if !nextSunrise.After(nextSunset) {
		t.FailNow()
	}
}

var london = Observer{Latitude: 51.509865, Longitude: -0.118092}

func TestDawn(t *testing.T) {
	type args struct {
		observer   Observer
		date       time.Time
		depression float64
	}
	tests := []struct {
		name    string
		args    args
		want    time.Time
		wantErr bool
	}{
		// Civil
		{args: args{observer: london, date: time.Date(2015, 12, 1, 0, 0, 0, 0, time.UTC), depression: DepressionCivil}, want: time.Date(2015, 12, 1, 7, 4, 0, 0, time.UTC)},
		{args: args{observer: london, date: time.Date(2015, 12, 2, 0, 0, 0, 0, time.UTC), depression: DepressionCivil}, want: time.Date(2015, 12, 2, 7, 5, 0, 0, time.UTC)},
		{args: args{observer: london, date: time.Date(2015, 12, 3, 0, 0, 0, 0, time.UTC), depression: DepressionCivil}, want: time.Date(2015, 12, 3, 7, 6, 0, 0, time.UTC)},
		{args: args{observer: london, date: time.Date(2015, 12, 12, 0, 0, 0, 0, time.UTC), depression: DepressionCivil}, want: time.Date(2015, 12, 12, 7, 16, 0, 0, time.UTC)},
		{args: args{observer: london, date: time.Date(2015, 12, 25, 0, 0, 0, 0, time.UTC), depression: DepressionCivil}, want: time.Date(2015, 12, 25, 7, 25, 0, 0, time.UTC)},
		// Nautical
		{args: args{observer: london, date: time.Date(2015, 12, 1, 0, 0, 0, 0, time.UTC), depression: DepressionNautical}, want: time.Date(2015, 12, 1, 6, 22, 0, 0, time.UTC)},
		{args: args{observer: london, date: time.Date(2015, 12, 2, 0, 0, 0, 0, time.UTC), depression: DepressionNautical}, want: time.Date(2015, 12, 2, 6, 23, 0, 0, time.UTC)},
		{args: args{observer: london, date: time.Date(2015, 12, 3, 0, 0, 0, 0, time.UTC), depression: DepressionNautical}, want: time.Date(2015, 12, 3, 6, 24, 0, 0, time.UTC)},
		{args: args{observer: london, date: time.Date(2015, 12, 12, 0, 0, 0, 0, time.UTC), depression: DepressionNautical}, want: time.Date(2015, 12, 12, 6, 33, 0, 0, time.UTC)},
		{args: args{observer: london, date: time.Date(2015, 12, 25, 0, 0, 0, 0, time.UTC), depression: DepressionNautical}, want: time.Date(2015, 12, 25, 6, 41, 0, 0, time.UTC)},
		// Astronomical
		{args: args{observer: london, date: time.Date(2015, 12, 1, 0, 0, 0, 0, time.UTC), depression: DepressionAstronomical}, want: time.Date(2015, 12, 1, 5, 41, 0, 0, time.UTC)},
		{args: args{observer: london, date: time.Date(2015, 12, 2, 0, 0, 0, 0, time.UTC), depression: DepressionAstronomical}, want: time.Date(2015, 12, 2, 5, 42, 0, 0, time.UTC)},
		{args: args{observer: london, date: time.Date(2015, 12, 3, 0, 0, 0, 0, time.UTC), depression: DepressionAstronomical}, want: time.Date(2015, 12, 3, 5, 44, 0, 0, time.UTC)},
		{args: args{observer: london, date: time.Date(2015, 12, 12, 0, 0, 0, 0, time.UTC), depression: DepressionAstronomical}, want: time.Date(2015, 12, 12, 5, 52, 0, 0, time.UTC)},
		{args: args{observer: london, date: time.Date(2015, 12, 25, 0, 0, 0, 0, time.UTC), depression: DepressionAstronomical}, want: time.Date(2015, 12, 25, 6, 1, 0, 0, time.UTC)},
		// near the date line the first transit estimate lands on the wrong day
		// and must be corrected (value from the Python astral 3.2 reference)
		{name: "date line", args: args{observer: Observer{Latitude: 78, Longitude: 179.9}, date: time.Date(2026, 11, 11, 0, 0, 0, 0, time.UTC), depression: DepressionCivil}, want: time.Date(2026, 11, 11, 22, 40, 43, 0, time.UTC)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Dawn(tt.args.observer, tt.args.date, tt.args.depression)
			if (err != nil) != tt.wantErr {
				t.Errorf("Dawn() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			almostEqualTime(t, got, tt.want, 60*time.Second)
		})
	}
}

func TestDusk(t *testing.T) {
	type args struct {
		observer   Observer
		date       time.Time
		depression float64
	}
	tests := []struct {
		name    string
		args    args
		want    time.Time
		wantErr bool
	}{
		// Civil
		{args: args{observer: london, date: time.Date(2015, 12, 1, 0, 0, 0, 0, time.UTC), depression: DepressionCivil}, want: time.Date(2015, 12, 1, 16, 34, 0, 0, time.UTC)},
		{args: args{observer: london, date: time.Date(2015, 12, 2, 0, 0, 0, 0, time.UTC), depression: DepressionCivil}, want: time.Date(2015, 12, 2, 16, 34, 0, 0, time.UTC)},
		{args: args{observer: london, date: time.Date(2015, 12, 3, 0, 0, 0, 0, time.UTC), depression: DepressionCivil}, want: time.Date(2015, 12, 3, 16, 33, 0, 0, time.UTC)},
		{args: args{observer: london, date: time.Date(2015, 12, 12, 0, 0, 0, 0, time.UTC), depression: DepressionCivil}, want: time.Date(2015, 12, 12, 16, 31, 0, 0, time.UTC)},
		{args: args{observer: london, date: time.Date(2015, 12, 25, 0, 0, 0, 0, time.UTC), depression: DepressionCivil}, want: time.Date(2015, 12, 25, 16, 36, 0, 0, time.UTC)},
		// Nautical
		{args: args{observer: london, date: time.Date(2015, 12, 1, 0, 0, 0, 0, time.UTC), depression: DepressionNautical}, want: time.Date(2015, 12, 1, 17, 16, 0, 0, time.UTC)},
		{args: args{observer: london, date: time.Date(2015, 12, 2, 0, 0, 0, 0, time.UTC), depression: DepressionNautical}, want: time.Date(2015, 12, 2, 17, 16, 0, 0, time.UTC)},
		{args: args{observer: london, date: time.Date(2015, 12, 3, 0, 0, 0, 0, time.UTC), depression: DepressionNautical}, want: time.Date(2015, 12, 3, 17, 16, 0, 0, time.UTC)},
		{args: args{observer: london, date: time.Date(2015, 12, 12, 0, 0, 0, 0, time.UTC), depression: DepressionNautical}, want: time.Date(2015, 12, 12, 17, 14, 0, 0, time.UTC)},
		{args: args{observer: london, date: time.Date(2015, 12, 25, 0, 0, 0, 0, time.UTC), depression: DepressionNautical}, want: time.Date(2015, 12, 25, 17, 19, 0, 0, time.UTC)},
		// Astronomical
		{args: args{observer: london, date: time.Date(2015, 12, 25, 0, 0, 0, 0, time.UTC), depression: DepressionAstronomical}, want: time.Date(2015, 12, 25, 17, 59, 0, 0, time.UTC)},
		{args: args{observer: london, date: time.Date(2021, 30, 6, 0, 0, 0, 0, time.UTC), depression: DepressionAstronomical}, wantErr: true},
		// near the date line the first transit estimate lands on the wrong day
		// and must be corrected (value from the Python astral 3.2 reference)
		{name: "date line", args: args{observer: Observer{Latitude: 78, Longitude: -179.9, Elevation: 1200}, date: time.Date(2024, 2, 29, 0, 0, 0, 0, time.UTC), depression: DepressionAstronomical}, want: time.Date(2024, 2, 29, 11, 3, 0, 0, time.UTC)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Dusk(tt.args.observer, tt.args.date, tt.args.depression)
			if (err != nil) != tt.wantErr {
				t.Errorf("Dawn() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			almostEqualTime(t, got, tt.want, 60*time.Second)
		})
	}
}

func TestSunrise(t *testing.T) {
	type args struct {
		observer Observer
		date     time.Time
	}
	tests := []struct {
		name    string
		args    args
		want    time.Time
		wantErr bool
	}{
		{args: args{observer: london, date: time.Date(2015, 1, 1, 0, 0, 0, 0, time.UTC)}, want: time.Date(2015, 1, 1, 8, 6, 0, 0, time.UTC)},
		{args: args{observer: london, date: time.Date(2015, 12, 1, 0, 0, 0, 0, time.UTC)}, want: time.Date(2015, 12, 1, 7, 43, 0, 0, time.UTC)},
		{args: args{observer: london, date: time.Date(2015, 12, 2, 0, 0, 0, 0, time.UTC)}, want: time.Date(2015, 12, 2, 7, 45, 0, 0, time.UTC)},
		{args: args{observer: london, date: time.Date(2015, 12, 3, 0, 0, 0, 0, time.UTC)}, want: time.Date(2015, 12, 3, 7, 46, 0, 0, time.UTC)},
		{args: args{observer: london, date: time.Date(2015, 12, 12, 0, 0, 0, 0, time.UTC)}, want: time.Date(2015, 12, 12, 7, 56, 0, 0, time.UTC)},
		{args: args{observer: london, date: time.Date(2015, 12, 25, 0, 0, 0, 0, time.UTC)}, want: time.Date(2015, 12, 25, 8, 5, 0, 0, time.UTC)},
		// near the date line the first transit estimate lands on the wrong day
		// and must be corrected (values from the Python astral 3.2 reference)
		{name: "date line", args: args{observer: Observer{Latitude: 78, Longitude: 179.9, Elevation: 1200}, date: time.Date(2019, 8, 29, 0, 0, 0, 0, time.UTC)}, want: time.Date(2019, 8, 29, 13, 38, 47, 0, time.UTC)},
		{name: "adjacent day retry", args: args{observer: Observer{Latitude: 69.6, Longitude: -105.2}, date: time.Date(2024, 2, 29, 0, 0, 0, 0, time.UTC)}, want: time.Date(2024, 2, 29, 14, 27, 57, 0, time.UTC)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Sunrise(tt.args.observer, tt.args.date)
			if (err != nil) != tt.wantErr {
				t.Errorf("Dawn() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			almostEqualTime(t, got, tt.want, 60*time.Second)
		})
	}
}

func TestSunset(t *testing.T) {
	type args struct {
		observer Observer
		date     time.Time
	}
	tests := []struct {
		name    string
		args    args
		want    time.Time
		wantErr bool
	}{
		{args: args{observer: london, date: time.Date(2015, 1, 1, 0, 0, 0, 0, time.UTC)}, want: time.Date(2015, 1, 1, 16, 1, 0, 0, time.UTC)},
		{args: args{observer: london, date: time.Date(2015, 12, 1, 0, 0, 0, 0, time.UTC)}, want: time.Date(2015, 12, 1, 15, 55, 0, 0, time.UTC)},
		{args: args{observer: london, date: time.Date(2015, 12, 2, 0, 0, 0, 0, time.UTC)}, want: time.Date(2015, 12, 2, 15, 54, 0, 0, time.UTC)},
		{args: args{observer: london, date: time.Date(2015, 12, 3, 0, 0, 0, 0, time.UTC)}, want: time.Date(2015, 12, 3, 15, 54, 0, 0, time.UTC)},
		{args: args{observer: london, date: time.Date(2015, 12, 12, 0, 0, 0, 0, time.UTC)}, want: time.Date(2015, 12, 12, 15, 51, 0, 0, time.UTC)},
		{args: args{observer: london, date: time.Date(2015, 12, 25, 0, 0, 0, 0, time.UTC)}, want: time.Date(2015, 12, 25, 15, 55, 0, 0, time.UTC)},
		// near the date line the first transit estimate lands on the wrong day
		// and must be corrected (values from the Python astral 3.2 reference)
		{name: "date line", args: args{observer: Observer{Latitude: -78, Longitude: -179.9}, date: time.Date(2019, 8, 29, 0, 0, 0, 0, time.UTC)}, want: time.Date(2019, 8, 29, 2, 56, 40, 0, time.UTC)},
		// sunset exists neither on this day nor after searching the adjacent day
		{name: "no sunset on date", wantErr: true, args: args{observer: Observer{Latitude: 69.6, Longitude: -105.2}, date: time.Date(2024, 2, 29, 0, 0, 0, 0, time.UTC)}},
		// in a zone west of UTC the first estimate can land on the previous
		// local day, so the search must move to the next day (astral 3.2 value)
		{name: "previous local day retry", args: args{observer: Observer{Latitude: 51.5, Longitude: 179.9}, date: time.Date(2015, 12, 1, 0, 0, 0, 0, time.FixedZone("UTC-10", -10*3600))}, want: time.Date(2015, 12, 2, 3, 54, 29, 0, time.UTC)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Sunset(tt.args.observer, tt.args.date)
			if (err != nil) != tt.wantErr {
				t.Errorf("Dawn() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			almostEqualTime(t, got, tt.want, 60*time.Second)
		})
	}
}

func TestNoon(t *testing.T) {
	type args struct {
		observer Observer
		date     time.Time
	}
	tests := []struct {
		name string
		args args
		want time.Time
	}{
		{args: args{observer: london, date: time.Date(2015, 12, 1, 0, 0, 0, 0, time.UTC)}, want: time.Date(2015, 12, 1, 11, 49, 0, 0, time.UTC)},
		{args: args{observer: london, date: time.Date(2015, 12, 2, 0, 0, 0, 0, time.UTC)}, want: time.Date(2015, 12, 2, 11, 49, 0, 0, time.UTC)},
		{args: args{observer: london, date: time.Date(2015, 12, 3, 0, 0, 0, 0, time.UTC)}, want: time.Date(2015, 12, 3, 11, 50, 0, 0, time.UTC)},
		{args: args{observer: london, date: time.Date(2015, 12, 12, 0, 0, 0, 0, time.UTC)}, want: time.Date(2015, 12, 12, 11, 54, 0, 0, time.UTC)},
		{args: args{observer: london, date: time.Date(2015, 12, 25, 0, 0, 0, 0, time.UTC)}, want: time.Date(2015, 12, 25, 12, 00, 0, 0, time.UTC)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Noon(tt.args.observer, tt.args.date)
			almostEqualTime(t, got, tt.want, 60*time.Second)
		})
	}
}

func TestMidnight(t *testing.T) {
	type args struct {
		observer Observer
		date     time.Time
	}
	tests := []struct {
		name string
		args args
		want time.Time
	}{
		// want values from the Python astral 3.2 reference implementation
		{args: args{observer: london, date: time.Date(2016, 2, 18, 0, 0, 0, 0, time.UTC)}, want: time.Date(2016, 2, 18, 0, 14, 24, 0, time.UTC)},
		{args: args{observer: london, date: time.Date(2016, 10, 26, 0, 0, 0, 0, time.UTC)}, want: time.Date(2016, 10, 25, 23, 44, 19, 0, time.UTC)},
		{args: args{observer: london, date: time.Date(2016, 9, 15, 0, 0, 0, 0, time.UTC)}, want: time.Date(2016, 9, 14, 23, 55, 22, 0, time.UTC)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Midnight(tt.args.observer, tt.args.date)
			almostEqualTime(t, got, tt.want, 2*time.Second)
		})
	}
}

func TestSolarEventErrors(t *testing.T) {
	tromso := Observer{Latitude: 69.6, Longitude: 18.8}
	winter := time.Date(2026, 12, 21, 0, 0, 0, 0, time.UTC)
	summer := time.Date(2026, 6, 21, 0, 0, 0, 0, time.UTC)

	for _, tt := range []struct {
		name      string
		direction SunDirection
		horizon   func(Observer, time.Time) (time.Time, error)
		civil     func(Observer, time.Time, float64) (time.Time, error)
	}{
		{"rising", SunDirectionRising, Sunrise, Dawn},
		{"setting", SunDirectionSetting, Sunset, Dusk},
	} {
		t.Run(tt.name, func(t *testing.T) {
			check := func(err, want error) {
				t.Helper()
				if !errors.Is(err, want) {
					t.Errorf("got %v, want %v", err, want)
				}
			}

			// Civil twilight occurs in winter, but the sun never rises.
			_, err := tt.civil(tromso, winter, DepressionCivil)
			check(err, nil)
			_, err = tt.horizon(tromso, winter)
			check(err, ErrAlwaysBelow)
			_, _, err = Twilight(tromso, winter, tt.direction)
			check(err, ErrAlwaysBelow)

			_, err = tt.horizon(tromso, summer)
			check(err, ErrAlwaysAbove)
			_, _, err = Twilight(tromso, summer, tt.direction)
			check(err, ErrAlwaysAbove)
			_, err = tt.civil(tromso, summer, DepressionCivil)
			check(err, ErrElevationNotReached)
			_, err = TimeAtElevation(tromso, -6, summer, tt.direction)
			check(err, ErrElevationNotReached)
			_, _, err = GoldenHour(tromso, winter, tt.direction)
			check(err, ErrElevationNotReached)
			_, _, err = BlueHour(tromso, summer, tt.direction)
			check(err, ErrElevationNotReached)

			// In Oulu the sun sets but never reaches -6 degrees.
			oulu := Observer{Latitude: 65.01, Longitude: 25.47}
			_, _, err = Twilight(oulu, summer, tt.direction)
			check(err, ErrElevationNotReached)
		})
	}
}

func TestTwilight(t *testing.T) {
	type args struct {
		observer  Observer
		date      time.Time
		direction SunDirection
	}
	tests := []struct {
		name      string
		args      args
		wantStart time.Time
		wantEnd   time.Time
		wantErr   bool
	}{
		// Rising
		{args: args{direction: SunDirectionRising, observer: london, date: time.Date(2019, 8, 29, 0, 0, 0, 0, time.UTC)}, wantStart: time.Date(2019, 8, 29, 4, 32, 0, 0, time.UTC), wantEnd: time.Date(2019, 8, 29, 5, 7, 0, 0, time.UTC)},
		// Setting
		{args: args{direction: SunDirectionSetting, observer: london, date: time.Date(2019, 8, 29, 0, 0, 0, 0, time.UTC)}, wantStart: time.Date(2019, 8, 29, 18, 54, 0, 0, time.UTC), wantEnd: time.Date(2019, 8, 29, 19, 30, 0, 0, time.UTC)},
		// The solar day differs from the calendar day
		{args: args{direction: SunDirectionRising, observer: tokyo, date: time.Date(2026, 6, 21, 0, 0, 0, 0, jst)}, wantStart: time.Date(2026, 6, 21, 3, 55, 12, 0, jst), wantEnd: time.Date(2026, 6, 21, 4, 25, 53, 0, jst)},
		{args: args{direction: SunDirectionRising, observer: newDelhi, date: time.Date(2026, 6, 21, 0, 0, 0, 0, ist)}, wantStart: time.Date(2026, 6, 21, 4, 56, 31, 0, ist), wantEnd: time.Date(2026, 6, 21, 5, 24, 0, 0, ist)},
		{args: args{direction: SunDirectionSetting, observer: honolulu, date: time.Date(2026, 6, 21, 0, 0, 0, 0, time.UTC)}, wantStart: time.Date(2026, 6, 21, 5, 15, 52, 0, time.UTC), wantEnd: time.Date(2026, 6, 21, 5, 41, 13, 0, time.UTC)},
		// Dusk is after midnight
		{args: args{direction: SunDirectionSetting, observer: reykjavik, date: time.Date(2026, 5, 14, 0, 0, 0, 0, time.UTC)}, wantStart: time.Date(2026, 5, 14, 22, 33, 46, 0, time.UTC), wantEnd: time.Date(2026, 5, 15, 0, 18, 22, 0, time.UTC)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			start, end, err := Twilight(tt.args.observer, tt.args.date, tt.args.direction)
			if (err != nil) != tt.wantErr {
				t.Errorf("Dawn() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			almostEqualTime(t, start, tt.wantStart, 60*time.Second)
			almostEqualTime(t, end, tt.wantEnd, 60*time.Second)
		})
	}
}

var (
	newDelhi  = Observer{Latitude: 28.644800, Longitude: 77.216721}
	tokyo     = Observer{Latitude: 35.68, Longitude: 139.69}
	honolulu  = Observer{Latitude: 21.3, Longitude: -157.86}
	reykjavik = Observer{Latitude: 64.15, Longitude: -21.94}

	ist = time.FixedZone("IST", 5*60*60+30*60)
	jst = time.FixedZone("JST", 9*60*60)
)

// TODO: FIXME
// func TestRahukaalam(t *testing.T) {
// 	type args struct {
// 		observer Observer
// 		date     time.Time
// 		daytime  bool
// 	}
// 	tests := []struct {
// 		name      string
// 		args      args
// 		wantStart time.Time
// 		wantEnd   time.Time
// 		wantErr   bool
// 	}{

// 		// 	datetime.date(2015, 12, 1),
// 		// 	(
// 		// 		datetime.datetime(2015, 12, 1, 9, 17),
// 		// 		datetime.datetime(2015, 12, 1, 10, 35),
// 		// 	),
// 		// ),
// 		// (
// 		// 	datetime.date(2015, 12, 2),
// 		// 	(
// 		// 		datetime.datetime(2015, 12, 2, 6, 40),
// 		// 		datetime.datetime(2015, 12, 2, 7, 58),
// 		// 	),

// 		// Day
// 		// {args: args{daytime: true, observer: newDelhi, date: time.Date(2015, 12, 1, 0, 0, 0, 0, time.UTC)}, wantStart: time.Date(2015, 12, 1, 9, 17, 0, 0, time.UTC), wantEnd: time.Date(2015, 12, 1, 10, 35, 0, 0, time.UTC)},
// 		// {args: args{daytime: true, observer: london, date: time.Date(2021, 4, 16, 0, 0, 0, 0, time.UTC)}, wantStart: time.Date(2021, 4, 16, 10, 15, 37, 0, time.UTC), wantEnd: time.Date(2021, 4, 16, 12, 0, 14, 0, time.UTC)},

// 		// Night
// 		// {args: args{daytime: true, observer: newDelhi, date: time.Date(2015, 12, 2, 0, 0, 0, 0, time.UTC)}, wantStart: time.Date(2015, 12, 2, 6, 40, 0, 0, time.UTC), wantEnd: time.Date(2015, 12, 2, 7, 58, 0, 0, time.UTC)},
// 	}
// 	for _, tt := range tests {
// 		t.Run(tt.name, func(t *testing.T) {
// 			start, end, err := Rahukaalam(tt.args.observer, tt.args.date, tt.args.daytime)
// 			if (err != nil) != tt.wantErr {
// 				t.Errorf("Dawn() error = %v, wantErr %v", err, tt.wantErr)
// 				return
// 			}
// 			require.True(t, almostEqual(start, tt.wantStart, 60*time.Second), "start want: %v but got: %v", tt.wantStart, start)
// 			require.True(t, almostEqual(end, tt.wantEnd, 60*time.Second), "end want: %v but got: %v", tt.wantEnd, end)
// 		})
// 	}
// }

func TestElevation(t *testing.T) {
	type args struct {
		observer   Observer
		date       time.Time
		refraction bool
	}
	tests := []struct {
		name    string
		args    args
		want    float64
		wantErr bool
	}{
		// want values from the Python astral 3.2 reference implementation
		{args: args{refraction: true, observer: london, date: time.Date(2015, 12, 14, 11, 0, 0, 0, time.UTC)}, want: 14.381085},
		{args: args{refraction: true, observer: london, date: time.Date(2015, 12, 14, 20, 1, 0, 0, time.UTC)}, want: -37.375495},
		// seconds within a minute must change the result (were truncated away)
		{args: args{refraction: true, observer: london, date: time.Date(2019, 8, 29, 19, 30, 0, 0, time.UTC)}, want: -6.021092},
		{args: args{refraction: true, observer: london, date: time.Date(2019, 8, 29, 19, 30, 30, 0, time.UTC)}, want: -6.093339},
		{args: args{refraction: true, observer: london, date: time.Date(2019, 8, 29, 19, 30, 59, 0, time.UTC)}, want: -6.163113},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Elevation(tt.args.observer, tt.args.date, tt.args.refraction)
			almostEqualFloat(t, got, tt.want, 0.001)
		})
	}
}

func TestAzimuth(t *testing.T) {
	type args struct {
		observer Observer
		date     time.Time
	}
	tests := []struct {
		name    string
		args    args
		want    float64
		wantErr bool
	}{
		// want values from the Python astral 3.2 reference implementation
		{args: args{observer: london, date: time.Date(2015, 12, 14, 11, 0, 0, 0, time.UTC)}, want: 166.974946},
		{args: args{observer: london, date: time.Date(2015, 12, 14, 20, 1, 0, 0, time.UTC)}, want: 279.416954},
		// seconds within a minute must change the result (were truncated away)
		{args: args{observer: london, date: time.Date(2019, 8, 29, 19, 30, 0, 0, time.UTC)}, want: 293.169715},
		{args: args{observer: london, date: time.Date(2019, 8, 29, 19, 30, 30, 0, time.UTC)}, want: 293.270788},
		{args: args{observer: london, date: time.Date(2019, 8, 29, 19, 30, 59, 0, time.UTC)}, want: 293.368541},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Azimuth(tt.args.observer, tt.args.date)
			almostEqualFloat(t, got, tt.want, 0.001)
		})
	}
}

func TestZenith(t *testing.T) {
	type args struct {
		observer   Observer
		date       time.Time
		refraction bool
	}
	tests := []struct {
		name    string
		args    args
		want    float64
		wantErr bool
	}{
		// want values from the Python astral 3.2 reference implementation.
		// The first case is Python's "2019-08-29 14:34 Europe/London" test case:
		// 14:34 BST is 13:34 UTC (the old disabled version used 14:34 UTC).
		{args: args{refraction: true, observer: london, date: time.Date(2019, 8, 29, 13, 34, 0, 0, time.UTC)}, want: 46.217065},
		{args: args{refraction: true, observer: london, date: time.Date(2020, 2, 3, 10, 37, 0, 0, time.UTC)}, want: 71.303377},
		// NREL SPA worked-example site and instant (Reda & Andreas 2004)
		{args: args{refraction: true, observer: Observer{Latitude: 39.742476, Longitude: -105.1786, Elevation: 1830.14}, date: time.Date(2003, 10, 17, 19, 30, 30, 0, time.UTC)}, want: 50.108638},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Zenith(tt.args.observer, tt.args.date, tt.args.refraction)
			almostEqualFloat(t, got, tt.want, 0.001)
		})
	}
}

func TestTimeAtElevation(t *testing.T) {
	type args struct {
		observer  Observer
		elevation float64
		date      time.Time
		direction SunDirection
	}
	tests := []struct {
		name    string
		args    args
		want    time.Time
		wantErr bool
	}{
		// Rising
		{args: args{direction: SunDirectionRising, elevation: 6, observer: london, date: time.Date(2016, 1, 4, 0, 0, 0, 0, time.UTC)}, want: time.Date(2016, 1, 4, 9, 5, 0, 0, time.UTC)},
		{args: args{direction: SunDirectionRising, elevation: 166, observer: london, date: time.Date(2016, 1, 4, 0, 0, 0, 0, time.UTC)}, want: time.Date(2016, 1, 4, 13, 20, 0, 0, time.UTC)},
		{args: args{direction: SunDirectionRising, elevation: 186, observer: london, date: time.Date(2015, 12, 1, 0, 0, 0, 0, time.UTC)}, want: time.Date(2015, 12, 1, 16, 34, 0, 0, time.UTC)},
		{args: args{direction: SunDirectionRising, elevation: -18, observer: london, date: time.Date(2016, 1, 4, 0, 0, 0, 0, time.UTC)}, want: time.Date(2016, 1, 4, 6, 0, 0, 0, time.UTC)},
		{name: "date line", args: args{direction: SunDirectionRising, elevation: 10, observer: Observer{Latitude: -78, Longitude: 179.9}, date: time.Date(2026, 3, 20, 0, 0, 0, 0, time.UTC)}, want: time.Date(2026, 3, 20, 21, 55, 14, 0, time.UTC)},
		// Setting
		{args: args{direction: SunDirectionSetting, elevation: 14, observer: london, date: time.Date(2016, 1, 4, 0, 0, 0, 0, time.UTC)}, want: time.Date(2016, 1, 4, 13, 20, 0, 0, time.UTC)},
		// Error
		{wantErr: true, args: args{direction: SunDirectionRising, elevation: 20, observer: london, date: time.Date(2016, 1, 4, 0, 0, 0, 0, time.UTC)}, want: time.Date(2016, 1, 4, 6, 0, 0, 0, time.UTC)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := TimeAtElevation(tt.args.observer, tt.args.elevation, tt.args.date, tt.args.direction)
			if (err != nil) != tt.wantErr {
				t.Errorf("Dawn() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			almostEqualTime(t, got, tt.want, 180*time.Second)
		})
	}
}

func TestDaylight(t *testing.T) {
	type args struct {
		observer Observer
		date     time.Time
	}
	tests := []struct {
		name      string
		args      args
		wantStart time.Time
		wantEnd   time.Time
		wantErr   bool
	}{
		{args: args{observer: london, date: time.Date(2016, 1, 6, 0, 0, 0, 0, time.UTC)}, wantStart: time.Date(2016, 1, 6, 8, 5, 0, 0, time.UTC), wantEnd: time.Date(2016, 1, 6, 16, 7, 0, 0, time.UTC)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotStart, gotEnd, err := Daylight(tt.args.observer, tt.args.date)
			if (err != nil) != tt.wantErr {
				t.Errorf("Dawn() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			almostEqualTime(t, gotStart, tt.wantStart, 60*time.Second)
			almostEqualTime(t, gotEnd, tt.wantEnd, 60*time.Second)
		})
	}
}

func TestNight(t *testing.T) {
	type args struct {
		observer Observer
		date     time.Time
	}
	tests := []struct {
		name      string
		args      args
		wantStart time.Time
		wantEnd   time.Time
		wantErr   bool
	}{
		{args: args{observer: london, date: time.Date(2016, 1, 6, 0, 0, 0, 0, time.UTC)}, wantStart: time.Date(2016, 1, 6, 16, 46, 0, 0, time.UTC), wantEnd: time.Date(2016, 1, 7, 7, 25, 0, 0, time.UTC)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotStart, gotEnd, err := Night(tt.args.observer, tt.args.date)
			if (err != nil) != tt.wantErr {
				t.Errorf("Dawn() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			almostEqualTime(t, gotStart, tt.wantStart, 90*time.Second)
			almostEqualTime(t, gotEnd, tt.wantEnd, 60*time.Second)
		})
	}
}

func TestGoldenHour(t *testing.T) {
	type args struct {
		observer  Observer
		date      time.Time
		direction SunDirection
	}
	tests := []struct {
		name      string
		args      args
		wantStart time.Time
		wantEnd   time.Time
		wantErr   bool
	}{
		{args: args{direction: SunDirectionRising, observer: newDelhi, date: time.Date(2015, 12, 1, 0, 0, 0, 0, time.UTC)}, wantStart: time.Date(2015, 12, 1, 1, 10, 10, 0, time.UTC), wantEnd: time.Date(2015, 12, 1, 2, 0, 43, 0, time.UTC)},
		{args: args{direction: SunDirectionSetting, observer: london, date: time.Date(2016, 5, 18, 0, 0, 0, 0, time.UTC)}, wantStart: time.Date(2016, 5, 18, 19, 1, 0, 0, time.UTC), wantEnd: time.Date(2016, 5, 18, 20, 17, 0, 0, time.UTC)},
		// The solar day differs from the calendar day
		{args: args{direction: SunDirectionRising, observer: tokyo, date: time.Date(2026, 6, 21, 0, 0, 0, 0, jst)}, wantStart: time.Date(2026, 6, 21, 4, 6, 53, 0, jst), wantEnd: time.Date(2026, 6, 21, 5, 2, 46, 0, jst)},
		{args: args{direction: SunDirectionRising, observer: newDelhi, date: time.Date(2026, 6, 21, 0, 0, 0, 0, ist)}, wantStart: time.Date(2026, 6, 21, 5, 6, 55, 0, ist), wantEnd: time.Date(2026, 6, 21, 5, 57, 35, 0, ist)},
		{args: args{direction: SunDirectionSetting, observer: honolulu, date: time.Date(2026, 6, 21, 0, 0, 0, 0, time.UTC)}, wantStart: time.Date(2026, 6, 21, 4, 44, 33, 0, time.UTC), wantEnd: time.Date(2026, 6, 21, 5, 31, 39, 0, time.UTC)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotStart, gotEnd, err := GoldenHour(tt.args.observer, tt.args.date, tt.args.direction)
			if (err != nil) != tt.wantErr {
				t.Errorf("Dawn() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			almostEqualTime(t, gotStart, tt.wantStart, 90*time.Second)
			almostEqualTime(t, gotEnd, tt.wantEnd, 60*time.Second)
		})
	}
}

func TestBlueHour(t *testing.T) {
	type args struct {
		observer  Observer
		date      time.Time
		direction SunDirection
	}
	tests := []struct {
		name      string
		args      args
		wantStart time.Time
		wantEnd   time.Time
		wantErr   bool
	}{
		{args: args{direction: SunDirectionRising, observer: london, date: time.Date(2016, 5, 19, 0, 0, 0, 0, time.UTC)}, wantStart: time.Date(2016, 5, 19, 3, 19, 0, 0, time.UTC), wantEnd: time.Date(2016, 5, 19, 3, 36, 0, 0, time.UTC)},
		{args: args{direction: SunDirectionSetting, observer: london, date: time.Date(2016, 5, 19, 0, 0, 0, 0, time.UTC)}, wantStart: time.Date(2016, 5, 19, 20, 18, 0, 0, time.UTC), wantEnd: time.Date(2016, 5, 19, 20, 35, 0, 0, time.UTC)},
		// The solar day differs from the calendar day
		{args: args{direction: SunDirectionRising, observer: tokyo, date: time.Date(2026, 6, 21, 0, 0, 0, 0, jst)}, wantStart: time.Date(2026, 6, 21, 3, 55, 12, 0, jst), wantEnd: time.Date(2026, 6, 21, 4, 6, 53, 0, jst)},
		{args: args{direction: SunDirectionRising, observer: newDelhi, date: time.Date(2026, 6, 21, 0, 0, 0, 0, ist)}, wantStart: time.Date(2026, 6, 21, 4, 56, 31, 0, ist), wantEnd: time.Date(2026, 6, 21, 5, 6, 55, 0, ist)},
		{args: args{direction: SunDirectionSetting, observer: honolulu, date: time.Date(2026, 6, 21, 0, 0, 0, 0, time.UTC)}, wantStart: time.Date(2026, 6, 21, 5, 31, 39, 0, time.UTC), wantEnd: time.Date(2026, 6, 21, 5, 41, 13, 0, time.UTC)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotStart, gotEnd, err := BlueHour(tt.args.observer, tt.args.date, tt.args.direction)
			if (err != nil) != tt.wantErr {
				t.Errorf("Dawn() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			almostEqualTime(t, gotStart, tt.wantStart, 90*time.Second)
			almostEqualTime(t, gotEnd, tt.wantEnd, 60*time.Second)
		})
	}
}

func TestAdjustToHorizon(t *testing.T) {
	type args struct {
		elevation float64
	}
	tests := []struct {
		name string
		args args
		want float64
	}{
		{args: args{elevation: 12000}, want: 3.517744168209966},
		{args: args{elevation: -1}, want: 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := adjust_to_horizon(tt.args.elevation)
			almostEqualFloat(t, got, tt.want, 0.0000000000001)
		})
	}
}

func TestAdjustToObscuringFeature(t *testing.T) {
	type args struct {
		elevation0 float64
		elevation1 float64
	}
	tests := []struct {
		name string
		args args
		want float64
	}{
		{args: args{elevation0: 0, elevation1: 100}, want: 0},
		{args: args{elevation0: 10, elevation1: 10}, want: 45},
		{args: args{elevation0: 3, elevation1: 4}, want: 53.130102354156},
		{args: args{elevation0: -10, elevation1: 10}, want: -45},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := adjust_to_obscuring_feature(tt.args.elevation0, tt.args.elevation1)
			almostEqualFloat(t, got, tt.want, 0.0000000000001)
		})
	}
}

func TestTimeAtElevationLocalDate(t *testing.T) {
	observer := Observer{Latitude: -33.87, Longitude: 151.21}
	date := time.Date(2024, 4, 8, 0, 0, 0, 0, time.FixedZone("AEST", 10*3600))
	apparent, err := TimeAtElevation(observer, 0, date, SunDirectionRising)
	if err != nil {
		t.Fatal(err)
	}
	geometric, err := TimeAtElevationWithRefraction(observer, 0, date, SunDirectionRising, false)
	if err != nil {
		t.Fatal(err)
	}
	if !sameCalendarDay(apparent, date) || !sameCalendarDay(geometric, date) || !apparent.Before(geometric) {
		t.Fatalf("apparent %v, geometric %v", apparent, geometric)
	}
	if h := Elevation(observer, geometric, false); h < -0.02 || h > 0.02 {
		t.Errorf("geometric elevation = %v", h)
	}
	later, err := TimeAtElevationWithRefraction(observer, 0, date.Add(12*time.Hour), SunDirectionRising, true)
	if err != nil || !later.Equal(apparent) {
		t.Errorf("got %v, %v; want %v", later, err, apparent)
	}
}
