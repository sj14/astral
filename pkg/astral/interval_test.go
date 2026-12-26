package astral

import (
	"testing"
	"time"
)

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
