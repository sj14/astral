package astral

import (
	"fmt"
	"math"
	"testing"
	"time"
)

func TestMoonPhase(t *testing.T) {
	// https://aa.usno.navy.mil/api/moon/phases/date?date=2024-04-08&nump=4
	tests := []struct {
		at   time.Time
		want float64
	}{
		{time.Date(2024, 4, 8, 18, 21, 0, 0, time.UTC), 0},
		{time.Date(2024, 4, 15, 19, 13, 0, 0, time.UTC), 7},
		{time.Date(2024, 4, 23, 23, 49, 0, 0, time.UTC), 14},
		{time.Date(2024, 5, 1, 11, 27, 0, 0, time.UTC), 21},
	}
	for _, tt := range tests {
		got := MoonPhase(tt.at)
		// Near new moon, values just below 28 are close to 0.
		diff := math.Abs(math.Remainder(float64(got)-tt.want, 28))
		if !(got >= 0 && got < 28 && diff < 0.1) {
			t.Errorf("MoonPhase(%v) = %v, want near %v", tt.at, got, tt.want)
		}
	}
}

func TestMoonPhaseTime(t *testing.T) {
	at := time.Date(2024, 4, 12, 23, 30, 0, 0, time.UTC)
	phase := MoonPhase(at)
	if MoonPhase(at.In(time.FixedZone("UTC+2", 7200))) != phase {
		t.Error("phase changed with time zone")
	}
	if MoonPhase(at.Add(time.Minute)) <= phase {
		t.Error("expected phase to advance within a minute")
	}
}

func TestMoonPhaseDescription(t *testing.T) {
	tests := []struct {
		phase float64
		want  string
	}{
		{0, "New Moon"},
		{1.75, "Waxing Crescent"},
		{7, "First Quarter"},
		{10.5, "Waxing Gibbous"},
		{14, "Full Moon"},
		{17.5, "Waning Gibbous"},
		{21, "Last Quarter"},
		{24.5, "Waning Crescent"},
		{26.25, "New Moon"},
		{27.99, "New Moon"},
	}
	for _, tt := range tests {
		got := Phase(tt.phase).String()
		if got != tt.want {
			t.Errorf("Phase(%v) = %q; want %q", tt.phase, got, tt.want)
		}
	}
	for _, invalid := range []float64{-1, 28, math.NaN()} {
		if Phase(invalid).String() != fmt.Sprintf("Phase(%v)", invalid) {
			t.Errorf("expected fallback for phase %v", invalid)
		}
	}
}
