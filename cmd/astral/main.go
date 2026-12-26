package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"time"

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
		timeFlag      = fs.String("time", "", "RFC3339 instant or YYYY-MM-DD at local noon (defaults to current time).")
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
	t, err := parseTime(*timeFlag, *zoneFlag)
	if err != nil {
		fmt.Fprintf(stderr, "failed parsing time: %v\n", err)
		return 2
	}
	r := calculateReport(observer, t)
	for _, diagnostic := range r.diagnostics {
		fmt.Fprintln(stderr, diagnostic)
	}
	printReport(stdout, r)
	return 0
}

func parseTime(value, zone string) (time.Time, error) {
	loc := time.Local
	if zone != "" {
		var err error
		loc, err = time.LoadLocation(zone)
		if err != nil {
			return time.Time{}, err
		}
	}
	if value == "" {
		return time.Now().In(loc), nil
	}
	if len(value) == len(time.DateOnly) {
		t, err := time.ParseInLocation(time.DateTime, value+" 12:00:00", loc)
		if err != nil {
			return time.Time{}, err
		}
		if t.Format(time.DateOnly) != value {
			return time.Time{}, fmt.Errorf("date %s does not exist in %s", value, loc)
		}
		return t, nil
	}
	t, err := time.Parse(time.RFC3339, value)
	if err == nil && zone != "" {
		t = t.In(loc)
	}
	return t, err
}
