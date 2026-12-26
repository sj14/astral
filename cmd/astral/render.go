package main

import (
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/logrusorgru/aurora/v4"
	"github.com/sj14/astral/pkg/astral"
)

func useColor(w io.Writer) bool {
	file, ok := w.(*os.File)
	if !ok || os.Getenv("NO_COLOR") != "" || os.Getenv("TERM") == "dumb" {
		return false
	}
	info, err := file.Stat()
	return err == nil && info.Mode()&os.ModeCharDevice != 0
}

func printReport(w io.Writer, r report) {
	fmt.Fprintf(w, "Date/Time\t%v\n", r.at.Format(time.UnixDate))
	fmt.Fprintf(w, "Latitude\t%v\nLongitude\t%v\nElevation\t%v\n\n", r.observer.Latitude, r.observer.Longitude, r.observer.Elevation)
	fmt.Fprintf(w, "Daylight\t%s\n", formatInterval(r.daylight))
	fmt.Fprintf(w, "Night-Time\t%s\n", formatInterval(r.night))
	fmt.Fprintf(w, "Moon Phase\t%v (%.2f)\n\n", r.phase, float64(r.phase))
	colors := aurora.New(aurora.WithColors(useColor(w)))
	printEvents(w, r.events, r.at, colors)
}

func formatInterval(interval astral.Interval) string {
	if interval == (astral.Interval{}) {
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
	for len(events) > 0 {
		ev := events[0]
		events = events[1:]
		agoOrUntil := formatOffset(ev.t.Sub(t))
		if ev.current {
			prefixDashes := strings.Repeat("┈", len(dateTimeFormat)-len(timeFormat)-1)
			midDashes := strings.Repeat("┈", len(agoOrUntil)+2)
			tStr := ev.t.Format(timeFormat)

			fmt.Fprintf(w, "%v %v %v %v %v\n", prefixDashes, tStr, midDashes, lastColor, dashes)
			continue
		}

		lastColor = colors.BgIndex(aurora.ColorIndex(ev.color), " ")
		labels := fmt.Sprintf("%-21s", ev.name)
		for len(events) > 0 && !events[0].current && events[0].t.Equal(ev.t) {
			labels += fmt.Sprintf("%-18s", events[0].name)
			events = events[1:]
		}
		fmt.Fprintf(w, "%v (%v) %v %s\n", ev.t.Format(dateTimeFormat), agoOrUntil, lastColor, strings.TrimRight(labels, " "))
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
