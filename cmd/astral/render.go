package main

import (
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/sj14/astral/pkg/astral"
)

const (
	colorMoonrise     = 252
	colorMoonset      = 244
	colorNautical     = 247
	colorAstronomical = 240
	colorRahu         = 99
	colorMidnight     = 0
	colorSunrise      = 214
	colorSunset       = 208
	colorNoon         = 226
	colorDawn         = 111
	colorDusk         = 250
)

type endpoints struct{ start, end uint8 }
type periodColors struct{ rising, setting endpoints }

var (
	goldenColors   = periodColors{rising: endpoints{colorSunset, colorNoon}, setting: endpoints{colorSunrise, colorDawn}}
	twilightColors = periodColors{rising: endpoints{colorDawn, colorSunrise}, setting: endpoints{colorSunset, colorDusk}}
	blueColors     = periodColors{rising: endpoints{colorDawn, colorSunset}, setting: endpoints{colorDawn, colorDusk}}
)

func colorBlock(index uint8, enabled bool) string {
	if !enabled {
		return " "
	}
	return fmt.Sprintf("\x1b[48;5;%dm \x1b[0m", index)
}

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
	printEvents(w, r.events, r.at, useColor(w))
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

func printEvents(w io.Writer, events []event, t time.Time, colors bool) {
	dashes := strings.Repeat("┈", 54)
	lastColor := colorBlock(colorMidnight, colors)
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

		lastColor = colorBlock(ev.color, colors)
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
