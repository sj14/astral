package main

import (
	"bytes"
	"strings"
	"testing"
	"time"
)

func runCLI(t *testing.T, args ...string) (stdout, stderr string, code int) {
	t.Helper()
	var outBuf, errBuf bytes.Buffer
	code = run(args, &outBuf, &errBuf)
	return outBuf.String(), errBuf.String(), code
}

func TestParseTime(t *testing.T) {
	at, err := parseTime("2026-03-29", "Europe/Berlin")
	if err != nil || at.Format(time.RFC3339) != "2026-03-29T12:00:00+02:00" {
		t.Fatalf("local noon: %v, %v", at, err)
	}
	if _, err := parseTime("2011-12-30", "Pacific/Apia"); err == nil {
		t.Fatal("accepted a skipped calendar date")
	}
}

func TestCLIOutput(t *testing.T) {
	stdout, stderr, code := runCLI(t, "-lat", "51.58", "-long", "6.52", "-time", "2021-04-30T21:12:11+02:00")
	if code != 0 {
		t.Fatalf("run returned exit code %d, stderr:\n%s", code, stderr)
	}

	for _, want := range []string{
		"Latitude\t51.58",
		"Longitude\t6.52",
		"Elevation\t0",
		"Daylight\t14h48m11s",
		"Night-Time\t9h9m55s",
		"Moon Phase\tWaning Gibbous (0.64)",
	} {
		if !strings.Contains(stdout, want) {
			t.Errorf("output missing %q\ngot:\n%s", want, stdout)
		}
	}

	// Events must be printed in chronological order.
	wantOrder := []string{
		"Midnight",
		"Dawn (Astronomical)",
		"Dawn (Nautical)",
		"Dawn (Civil)",
		"Golden Hour Start",
		"Sunrise",
		"Golden Hour End",
		"Rahukaalam Start",
		"Noon",
		"Rahukaalam End",
		"Golden Hour Start",
		"Sunset",
		"Golden Hour End",
		"Dusk (Civil)",
		"Dusk (Nautical)",
		"Dusk (Astronomical)",
	}
	pos := 0
	for _, want := range wantOrder {
		idx := strings.Index(stdout[pos:], want)
		if idx == -1 {
			t.Fatalf("expected %q to appear after position %d, not found in:\n%s", want, pos, stdout)
		}
		pos += idx + len(want)
	}
}

func TestCLIOutputUnreachableEventsOmitted(t *testing.T) {
	// At this latitude around midsummer the sun never gets 18 degrees below
	// the horizon, so astronomical dawn/dusk don't occur. Regression test for
	// a bug where the resulting zero-value time.Time was still rendered as a
	// bogus "Jan  1 00:00" entry instead of being left out.
	stdout, stderr, code := runCLI(t, "-lat", "51.58", "-long", "6.52", "-time", "2026-06-21T12:00:00+02:00")
	if code != 0 {
		t.Fatalf("run returned exit code %d, stderr:\n%s", code, stderr)
	}

	if strings.Contains(stdout, "Jan  1") {
		t.Errorf("output contains a stale zero-value time entry:\n%s", stdout)
	}
	for _, unwanted := range []string{"Dawn (Astronomical)", "Dusk (Astronomical)"} {
		if strings.Contains(stdout, unwanted) {
			t.Errorf("expected %q to be omitted when unreachable, got:\n%s", unwanted, stdout)
		}
	}
	if stderr != "" {
		t.Errorf("unexpected diagnostics: %s", stderr)
	}
}

func TestCLIOutputPolarDayOmitsSunriseSunset(t *testing.T) {
	// Above the Arctic Circle in midsummer the sun never sets, so sunrise,
	// sunset and everything derived from them must be omitted rather than
	// shown with a bogus zero-value time or a garbage duration.
	stdout, stderr, code := runCLI(t, "-lat", "78", "-long", "15", "-time", "2026-06-21T12:00:00+02:00")
	if code != 0 {
		t.Fatalf("run returned exit code %d, stderr:\n%s", code, stderr)
	}

	if stderr != "" {
		t.Errorf("unexpected diagnostics: %s", stderr)
	}
	if !strings.Contains(stdout, "Daylight\tn/a") {
		t.Errorf("expected Daylight to be n/a, got:\n%s", stdout)
	}
	if !strings.Contains(stdout, "Night-Time\tn/a") {
		t.Errorf("expected Night-Time to be n/a, got:\n%s", stdout)
	}

	for _, unwanted := range []string{"Sunrise", "Sunset", "Dawn", "Dusk", "Golden Hour", "Rahukaalam"} {
		if strings.Contains(stdout, unwanted) {
			t.Errorf("expected %q to be omitted during polar day, got:\n%s", unwanted, stdout)
		}
	}
	for _, want := range []string{"Midnight", "Noon"} {
		if !strings.Contains(stdout, want) {
			t.Errorf("expected %q to still be present, got:\n%s", want, stdout)
		}
	}
}

func TestCLIPolarTransition(t *testing.T) {
	out, stderr, code := runCLI(t, "-lat", "69.65", "-long", "18.96", "-time", "2026-05-18", "-tz", "Europe/Oslo")
	if code != 0 || stderr != "" || !strings.Contains(out, "Daylight\tn/a") || !strings.Contains(out, "Sunrise") {
		t.Fatalf("exit %d: %s\n%s", code, out, stderr)
	}
}

func TestColorBlock(t *testing.T) {
	if colorBlock(99, false) != " " || colorBlock(99, true) != "\x1b[48;5;99m \x1b[0m" {
		t.Fatal("unexpected terminal color sequence")
	}
}

func TestCLIVersion(t *testing.T) {
	stdout, stderr, code := runCLI(t, "-version")
	if code != 0 {
		t.Fatalf("run returned exit code %d, stderr:\n%s", code, stderr)
	}
	for _, want := range []string{"version:", "commit:", "date:"} {
		if !strings.Contains(stdout, want) {
			t.Errorf("version output missing %q:\n%s", want, stdout)
		}
	}
}

func TestTokyoInUTC(t *testing.T) {
	out, stderr, code := runCLI(t, "-lat", "35.68", "-long", "139.69", "-time", "2026-06-21T12:00:00Z")
	if code != 0 || !strings.Contains(out, "Daylight\t14h") || !strings.Contains(out, "Night-Time\t9h") {
		t.Fatalf("exit %d: %s\n%s", code, out, stderr)
	}
}

func TestCLIInvalidTime(t *testing.T) {
	_, stderr, code := runCLI(t, "-time", "not-a-time")
	if code != 2 {
		t.Fatal("expected run to return a non-zero exit code for an invalid -time value")
	}
	if !strings.Contains(stderr, "failed parsing time") {
		t.Errorf("expected stderr to mention the parse failure, got:\n%s", stderr)
	}
}

func TestPolarBlueHour(t *testing.T) {
	out, stderr, code := runCLI(t, "-lat", "69.65", "-long", "18.96", "-time", "2026-12-21", "-tz", "Europe/Oslo")
	if code != 0 || !strings.Contains(out, "12:00:00 CET") || strings.Contains(out, "Twilight") || strings.Contains(out, "Golden Hour") || strings.Count(out, "Blue Hour Start") != 2 || strings.Count(out, "Blue Hour End") != 2 {
		t.Fatalf("exit %d: %s\n%s", code, out, stderr)
	}
}

func TestUnexpectedArgument(t *testing.T) {
	if _, stderr, code := runCLI(t, "extra"); code != 2 || !strings.Contains(stderr, "extra") {
		t.Fatalf("exit %d: %s", code, stderr)
	}
}

func TestCLIUnknownFlag(t *testing.T) {
	_, stderr, code := runCLI(t, "-nope")
	if code == 0 {
		t.Fatal("expected run to return a non-zero exit code for an unknown flag")
	}
	if strings.Count(stderr, "flag provided but not defined") != 1 {
		t.Errorf("expected the flag error to be written exactly once, got:\n%s", stderr)
	}
}

func TestCLIMissingMoonrise(t *testing.T) {
	out, stderr, code := runCLI(t, "-lat", "51.48", "-long", "0", "-time", "2024-03-30T12:00:00Z")
	if code != 0 || strings.Contains(out, "Moonrise") || !strings.Contains(out, "Moonset") || stderr != "" {
		t.Fatalf("exit %d: %s\n%s", code, out, stderr)
	}
}

func TestFormatOffset(t *testing.T) {
	for d, want := range map[time.Duration]string{
		0: "+00:00", -time.Second: "-00:00", 25*time.Hour + 2*time.Minute: "+25:02", -61 * time.Minute: "-01:01",
	} {
		if got := formatOffset(d); got != want {
			t.Errorf("formatOffset(%v) = %s, want %s", d, got, want)
		}
	}
}

func TestCLIInvalidObserverAndZone(t *testing.T) {
	for _, args := range [][]string{{"-lat", "NaN"}, {"-long", "181"}, {"-elev", "Inf"}, {"-tz", "Invalid/Zone"}} {
		out, stderr, code := runCLI(t, args...)
		if code != 2 || out != "" || stderr == "" {
			t.Errorf("%v: exit %d, stdout %q, stderr %q", args, code, out, stderr)
		}
	}
}

func TestCLITimeZoneAndPlainOutput(t *testing.T) {
	out, stderr, code := runCLI(t, "-time", "2025-06-01T23:00:00Z", "-tz", "Europe/Berlin", "-lat", "52.52", "-long", "13.405")
	if code != 0 || !strings.Contains(out, "Jun  2 01:00:00 CEST") || strings.Contains(out, "\x1b") {
		t.Fatalf("exit %d: %s\n%s", code, out, stderr)
	}
}
