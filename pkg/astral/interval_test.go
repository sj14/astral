package astral

import (
	"testing"
	"time"
)

func TestRahukaalam(t *testing.T) {
	delhi := Observer{Latitude: 28.61, Longitude: 77.21}
	ist := time.FixedZone("IST", 5*3600+30*60)
	monday := time.Date(2026, 6, 15, 0, 0, 0, 0, ist)
	for day, part := range []int{2, 7, 5, 6, 4, 3, 8} {
		date := monday.AddDate(0, 0, day)
		for _, tc := range []struct {
			name       string
			span, rahu func(time.Time) (Interval, error)
		}{
			{"day", delhi.Daylight, delhi.Rahukaalam},
			{"night", delhi.SunsetToSunrise, delhi.NightRahukaalam},
		} {
			span, err := tc.span(date)
			if err != nil {
				t.Fatal(err)
			}
			got, err := tc.rahu(date)
			if err != nil {
				t.Fatal(err)
			}
			eighth := span.Duration() / 8
			want := span.Start.Add(time.Duration(part-1) * eighth)
			if got.Start.Sub(want).Abs() >= 8*time.Nanosecond || (got.Duration()-eighth).Abs() > time.Nanosecond {
				t.Errorf("%s %s: got %v, want part %d of %v", date.Weekday(), tc.name, got, part, span)
			}
			if part == 8 && !got.End.Equal(span.End) {
				t.Errorf("%s: last eighth ends at %v, want %v", tc.name, got.End, span.End)
			}
		}
	}
}

func TestSolarIntervals(t *testing.T) {
	berlin, err := time.LoadLocation("Europe/Berlin")
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name     string
		observer Observer
		date     time.Time
	}{
		{"Tokyo in UTC", Observer{Latitude: 35.68, Longitude: 139.69}, time.Date(2026, 6, 21, 12, 0, 0, 0, time.UTC)},
		{"Honolulu in UTC", Observer{Latitude: 21.31, Longitude: -157.86}, time.Date(2026, 6, 21, 12, 0, 0, 0, time.UTC)},
		{"spring forward", Observer{Latitude: 52.52, Longitude: 13.405}, time.Date(2026, 3, 28, 12, 0, 0, 0, berlin)},
		{"fall back", Observer{Latitude: 52.52, Longitude: 13.405}, time.Date(2026, 10, 24, 12, 0, 0, 0, berlin)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for name, interval := range map[string]func(Observer, time.Time) (Interval, error){
				"daylight": Observer.Daylight, "civil night": Observer.CivilNight, "sunset to sunrise": Observer.SunsetToSunrise,
			} {
				span, err := interval(tc.observer, tc.date)
				start, end := span.Start, span.End
				if err != nil || !sameCalendarDay(start, tc.date) || end.Sub(start) < 6*time.Hour || end.Sub(start) > 18*time.Hour {
					t.Errorf("%s: %v to %v: %v", name, start, end, err)
				}
			}
		})
	}
}
