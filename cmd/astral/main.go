package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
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
		timeFlag      = fs.String("time", time.Now().Format(time.RFC3339), "RFC3339 instant or YYYY-MM-DD at local noon.")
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

	if fs.NArg() != 0 {
		fmt.Fprintf(stderr, "unexpected argument: %s\n", fs.Arg(0))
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
	loc, err := time.LoadLocation(*zoneFlag)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}
	var t time.Time
	if len(*timeFlag) == len(time.DateOnly) {
		if *zoneFlag == "" {
			loc = time.Local
		}
		t, err = time.ParseInLocation(time.DateTime, *timeFlag+" 12:00:00", loc)
	} else {
		t, err = time.Parse(time.RFC3339, *timeFlag)
		if *zoneFlag != "" {
			t = t.In(loc)
		}
	}
	if err != nil {
		fmt.Fprintf(stderr, "failed parsing time: %v\n", err)
		return 2
	}
	colors := aurora.New(aurora.WithColors(useColor(stdout)))
	daylight, dayErr := observer.Daylight(t)
	events, diagnostics := calculateEvents(observer, t, daylight, dayErr)
	for _, diagnostic := range diagnostics {
		fmt.Fprintln(stderr, diagnostic)
	}
	moonPhase := astral.MoonPhase(t)
	fmt.Fprintf(stdout, "Date/Time\t%v\n", t.Format(time.UnixDate))
	fmt.Fprintf(stdout, "Latitude\t%v\nLongitude\t%v\nElevation\t%v\n", *latFlag, *longFlag, *elevationFlag)
	fmt.Fprintln(stdout)
	fmt.Fprintf(stdout, "Daylight\t%s\n", formatInterval(daylight, dayErr))
	fmt.Fprintf(stdout, "Night-Time\t%s\n", formatInterval(observer.SunsetToSunrise(t)))
	fmt.Fprintf(stdout, "Moon Phase\t%v (%.2f)\n", moonPhase, float64(moonPhase))
	fmt.Fprintln(stdout)
	printEvents(stdout, events, t, colors)

	return 0
}
