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
		{time.Date(2024, 4, 15, 19, 13, 0, 0, time.UTC), 0.25},
		{time.Date(2024, 4, 23, 23, 49, 0, 0, time.UTC), 0.5},
		{time.Date(2024, 5, 1, 11, 27, 0, 0, time.UTC), 0.75},
	}
	for _, tt := range tests {
		got := MoonPhase(tt.at)
		// Near new moon, values just below 1 are close to 0.
		diff := math.Abs(math.Remainder(float64(got)-tt.want, 1))
		if !(got >= 0 && got < 1 && diff < 0.1/28) {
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
		{0.0625, "Waxing Crescent"},
		{0.25, "First Quarter"},
		{0.375, "Waxing Gibbous"},
		{0.5, "Full Moon"},
		{0.625, "Waning Gibbous"},
		{0.75, "Last Quarter"},
		{0.875, "Waning Crescent"},
		{0.9375, "New Moon"},
		{0.999, "New Moon"},
	}
	for _, tt := range tests {
		got := Phase(tt.phase).String()
		if got != tt.want {
			t.Errorf("Phase(%v) = %q; want %q", tt.phase, got, tt.want)
		}
	}
	for _, invalid := range []float64{-1, 1, math.NaN()} {
		if Phase(invalid).String() != fmt.Sprintf("Phase(%v)", invalid) {
			t.Errorf("expected fallback for phase %v", invalid)
		}
	}
}
