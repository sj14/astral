package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/logrusorgru/aurora/v4"
	"github.com/sj14/astral/pkg/astral"
)

var (
	// will be replaced during the build process
	version = "undefined"
	commit  = "undefined"
	date    = "undefined"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

// run executes the CLI, writing normal output to stdout and diagnostics
// (non-fatal event errors, flag usage, fatal errors) to stderr, and
// returning the process exit code. It never calls os.Exit itself so it
// can be exercised directly from tests.
func run(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("astral", flag.ContinueOnError)
	fs.SetOutput(stderr)

	var (
		zoneFlag      = fs.String("tz", "", "IANA time zone for event dates and display, e.g. Europe/Berlin.")
		timeFlag      = fs.String("time", time.Now().Format(time.RFC3339), "Day/time used for the calculation.")
		latFlag       = fs.Float64("lat", 0, "Latitude of the observer. Northern latitudes should be positive.")
		longFlag      = fs.Float64("long", 0, "Longitude of the observer. Eastern longitudes should be positive.")
		elevationFlag = fs.Float64("elev", 0, "Observer elevation in metres above sea level.")
		versionFlag   = fs.Bool("version", false, fmt.Sprintf("Print version information of this release (%v).", version))
	)
	if err := fs.Parse(args); err != nil {
		// fs already wrote the error and usage to stderr.
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}

	if *versionFlag {
		fmt.Fprintf(stdout, "version: %v\n", version)
		fmt.Fprintf(stdout, "commit: %v\n", commit)
		fmt.Fprintf(stdout, "date: %v\n", date)
		return 0
	}

	observer := astral.Observer{Latitude: *latFlag, Longitude: *longFlag, Elevation: *elevationFlag}

	if err := observer.Validate(); err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}
	t, err := time.Parse(time.RFC3339, *timeFlag)
	if err != nil {
		fmt.Fprintf(stderr, "failed parsing time: %v\n", err)
		return 1
	}

	if *zoneFlag != "" {
		loc, err := time.LoadLocation(*zoneFlag)
		if err != nil {
			fmt.Fprintln(stderr, err)
			return 2
		}
		t = t.In(loc)
	}
	colors := aurora.New(aurora.WithColors(useColor(stdout)))
	events := calculateEvents(observer, t, stderr, colors)
	moonPhase := astral.MoonPhase(t)
	moonDesc, err := astral.MoonPhaseDescription(moonPhase)
	if err != nil {
		fmt.Fprintf(stderr, "failed parsing moon phase: %v\n", err)
		return 1
	}

	slices.SortFunc(events, func(a, b event) int { return a.t.Compare(b.t) })

	fmt.Fprintf(stdout, "Date/Time\t%v\n", t.Format(time.UnixDate))
	fmt.Fprintf(stdout, "Latitude\t%v\nLongitude\t%v\nElevation\t%v\n", *latFlag, *longFlag, *elevationFlag)
	fmt.Fprintln(stdout)
	fmt.Fprintf(stdout, "Daylight\t%s\n", formatInterval(observer.Daylight(t)))
	fmt.Fprintf(stdout, "Night-Time\t%s\n", formatInterval(observer.SunsetToSunrise(t)))
	fmt.Fprintf(stdout, "Moon Phase\t%v (%.2f)\n", moonDesc, moonPhase)
	fmt.Fprintln(stdout)
	printEvents(stdout, events, t, colors)

	return 0
}

func useColor(w io.Writer) bool {
	file, ok := w.(*os.File)
	if !ok || os.Getenv("NO_COLOR") != "" || os.Getenv("TERM") == "dumb" {
		return false
	}
	info, err := file.Stat()
	return err == nil && info.Mode()&os.ModeCharDevice != 0
}

func calculateEvents(observer astral.Observer, t time.Time, stderr io.Writer, colors *aurora.Aurora) []event {
	events := []event{{t: t, current: true}}
	// addEvent records an event for display, unless err is non-nil (in which
	// case the event never occurred and its zero-value time must not be shown).
	addEvent := func(at time.Time, err error, ev event) {
		if err != nil {
			fmt.Fprintf(stderr, "%s: %v\n", ev.name, err)
			return
		}
		ev.t = at
		events = append(events, ev)
	}

	dawnCivil, err := observer.Dawn(t, astral.Civil)
	addEvent(dawnCivil, err, event{name: "Dawn (Civil)", color: colors.BgIndex(111, " "), twilight: "Twilight Start", blueHour: "Blue Hour Start"})

	dawnAstronomical, err := observer.Dawn(t, astral.Astronomical)
	addEvent(dawnAstronomical, err, event{name: "Dawn (Astronomical)", color: colors.BgGray(8, " ")})

	dawnNautical, err := observer.Dawn(t, astral.Nautical)
	addEvent(dawnNautical, err, event{name: "Dawn (Nautical)", color: colors.BgGray(15, " ")})

	goldenRising, err := observer.GoldenHour(t, astral.Rising)
	if err != nil {
		fmt.Fprintf(stderr, "Golden hour (rising): %v\n", err)
	} else {
		addEvent(goldenRising.Start, nil, event{name: "Golden Hour Start", color: colors.BgIndex(208, " "), blueHour: "Blue Hour End"})
		addEvent(goldenRising.End, nil, event{name: "Golden Hour End", color: colors.BgIndex(226, " ")})
	}

	sunrise, sunriseErr := observer.Sunrise(t)
	addEvent(sunrise, sunriseErr, event{name: "Sunrise", color: colors.BgIndex(214, " "), twilight: "Twilight End"})

	rahu, err := observer.Rahukaalam(t)
	if err != nil {
		fmt.Fprintf(stderr, "Rahukaalam: %v\n", err)
	} else {
		addEvent(rahu.Start, nil, event{name: "Rahukaalam Start", color: colors.BgIndex(99, " ")})
		addEvent(rahu.End, nil, event{name: "Rahukaalam End", color: colors.BgIndex(99, " ")})
	}

	noon := observer.Noon(t)
	addEvent(noon, nil, event{name: "Noon", color: colors.BgIndex(226, " ")})

	goldenSetting, err := observer.GoldenHour(t, astral.Setting)
	if err != nil {
		fmt.Fprintf(stderr, "Golden hour (setting): %v\n", err)
	} else {
		addEvent(goldenSetting.Start, nil, event{name: "Golden Hour Start", color: colors.BgIndex(214, " ")})
		addEvent(goldenSetting.End, nil, event{name: "Golden Hour End", color: colors.BgIndex(111, " "), blueHour: "Blue Hour Start"})
	}

	sunset, sunsetErr := observer.Sunset(t)
	addEvent(sunset, sunsetErr, event{name: "Sunset", color: colors.BgIndex(208, " "), twilight: "Twilight Start"})

	duskCivil, err := observer.Dusk(t, astral.Civil)
	addEvent(duskCivil, err, event{name: "Dusk (Civil)", color: colors.BgGray(18, " "), twilight: "Twilight End", blueHour: "Blue Hour End"})

	duskNautical, err := observer.Dusk(t, astral.Nautical)
	addEvent(duskNautical, err, event{name: "Dusk (Nautical)", color: colors.BgGray(15, " ")})

	duskAstronomical, err := observer.Dusk(t, astral.Astronomical)
	addEvent(duskAstronomical, err, event{name: "Dusk (Astronomical)", color: colors.BgGray(8, " ")})

	midnight := observer.Midnight(t)
	addEvent(midnight, nil, event{name: "Midnight", color: colors.BgBlack(" ")})

	moonrise, err := observer.Moonrise(t)
	addEvent(moonrise, err, event{name: "Moonrise", color: colors.BgGray(20, " ")})
	moonset, err := observer.Moonset(t)
	addEvent(moonset, err, event{name: "Moonset", color: colors.BgGray(12, " ")})

	return events
}

func formatInterval(interval astral.Interval, err error) string {
	if err != nil {
		return "n/a"
	}
	return interval.Duration().Truncate(time.Second).String()
}

const (
	dateTimeFormat = "Jan _2 15:04"
	timeFormat     = "15:04"
)

func printEvents(w io.Writer, events []event, t time.Time, colors *aurora.Aurora) {
	dashes := strings.Repeat("┈", 54)
	lastColor := colors.BgBlack(" ")
	for _, ev := range events {
		agoOrUntil := formatOffset(ev.t.Sub(t))
		if ev.current {
			prefixDashes := strings.Repeat("┈", len(dateTimeFormat)-len(timeFormat)-1)
			midDashes := strings.Repeat("┈", len(agoOrUntil)+2)
			tStr := ev.t.Format(timeFormat)

			fmt.Fprintf(w, "%v %v %v %v %v\n", prefixDashes, tStr, midDashes, lastColor, dashes)
			continue
		}

		lastColor = ev.color
		desc := fmt.Sprintf("%-21s%-18s%s", ev.name, ev.twilight, ev.blueHour)
		fmt.Fprintf(w, "%v (%v) %v %s\n", ev.t.Format(dateTimeFormat), agoOrUntil, ev.color, strings.TrimRight(desc, " "))
	}
}

func formatOffset(d time.Duration) string {
	sign := "+"
	if d < 0 {
		sign = "-"
	}
	d = d.Abs()
	return fmt.Sprintf("%s%02d:%02d", sign, d/time.Hour, d/time.Minute%60)
}

type event struct {
	current                  bool
	t                        time.Time
	color                    aurora.Value
	name, twilight, blueHour string
}
