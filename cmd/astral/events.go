package main

import (
	"fmt"
	"slices"
	"time"

	"github.com/sj14/astral/pkg/astral"
)

type event struct {
	t       time.Time
	name    string
	color   uint8
	current bool
}

const (
	colorSunrise = 214
	colorSunset  = 208
	colorNoon    = 226
	colorDawn    = 111
	colorDusk    = 250
)

type report struct {
	at              time.Time
	observer        astral.Observer
	daylight, night astral.Interval
	phase           astral.Phase
	events          []event
	diagnostics     []string
}

func calculateReport(o astral.Observer, t time.Time) report {
	r := report{at: t, observer: o, phase: astral.MoonPhase(t), events: []event{{t: t, current: true}}}
	add := func(name string, color uint8, at time.Time, err error) {
		if err != nil {
			r.diagnostics = append(r.diagnostics, fmt.Sprintf("%s: %v", name, err))
			return
		}
		r.events = append(r.events, event{t: at, name: name, color: color})
	}
	add("Midnight", 0, o.Midnight(t), nil)
	add("Noon", colorNoon, o.Noon(t), nil)
	at, err := o.Moonrise(t)
	add("Moonrise", 252, at, err)
	at, err = o.Moonset(t)
	add("Moonset", 244, at, err)
	at, err = o.Sunrise(t)
	add("Sunrise", colorSunrise, at, err)
	at, err = o.Sunset(t)
	add("Sunset", colorSunset, at, err)
	for _, level := range []struct {
		name       string
		elevation  float64
		dawn, dusk uint8
	}{
		{"Civil", astral.Civil, colorDawn, colorDusk},
		{"Nautical", astral.Nautical, 247, 247},
		{"Astronomical", astral.Astronomical, 240, 240},
	} {
		at, err = o.Dawn(t, level.elevation)
		add("Dawn ("+level.name+")", level.dawn, at, err)
		at, err = o.Dusk(t, level.elevation)
		add("Dusk ("+level.name+")", level.dusk, at, err)
	}
	r.daylight, err = o.Daylight(t)
	if err != nil {
		r.diagnostics = append(r.diagnostics, fmt.Sprintf("Daylight: %v", err))
	} else {
		rahu := r.daylight.Rahukaalam()
		add("Rahukaalam Start", 99, rahu.Start, nil)
		add("Rahukaalam End", 99, rahu.End, nil)
	}
	r.night, err = o.SunsetToSunrise(t)
	if err != nil {
		r.diagnostics = append(r.diagnostics, fmt.Sprintf("Night-Time: %v", err))
	}
	for _, period := range []struct {
		name                                 string
		calculate                            func(time.Time, astral.Direction) (astral.Interval, error)
		riseStart, riseEnd, setStart, setEnd uint8
	}{
		{"Golden Hour", o.GoldenHour, colorSunset, colorNoon, colorSunrise, colorDawn},
		{"Twilight", o.Twilight, colorDawn, colorSunrise, colorSunset, colorDusk},
		{"Blue Hour", o.BlueHour, colorDawn, colorSunset, colorDawn, colorDusk},
	} {
		for _, direction := range []astral.Direction{astral.Rising, astral.Setting} {
			start, end := period.riseStart, period.riseEnd
			side := "rising"
			if direction == astral.Setting {
				start, end = period.setStart, period.setEnd
				side = "setting"
			}
			span, err := period.calculate(t, direction)
			if err != nil {
				r.diagnostics = append(r.diagnostics, fmt.Sprintf("%s (%s): %v", period.name, side, err))
				continue
			}
			add(period.name+" Start", start, span.Start, nil)
			add(period.name+" End", end, span.End, nil)
		}
	}
	slices.SortStableFunc(r.events, func(a, b event) int { return a.t.Compare(b.t) })
	return r
}
