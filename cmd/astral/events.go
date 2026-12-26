package main

import (
	"errors"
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

type report struct {
	at              time.Time
	observer        astral.Observer
	daylight, night astral.Interval
	phase           astral.Phase
	events          []event
	diagnostics     []string
}

func (r *report) diagnose(name string, err error) {
	if !errors.Is(err, astral.ErrNoEvent) {
		r.diagnostics = append(r.diagnostics, fmt.Sprintf("%s: %v", name, err))
	}
}

func calculateReport(o astral.Observer, t time.Time) report {
	r := report{at: t, observer: o, phase: astral.MoonPhase(t), events: []event{{t: t, current: true}}}
	add := func(name string, color uint8, at time.Time, err error) {
		if err != nil {
			r.diagnose(name, err)
			return
		}
		r.events = append(r.events, event{t: at, name: name, color: color})
	}
	add("Midnight", colorMidnight, o.Midnight(t), nil)
	add("Noon", colorNoon, o.Noon(t), nil)
	at, err := o.Moonrise(t)
	add("Moonrise", colorMoonrise, at, err)
	at, err = o.Moonset(t)
	add("Moonset", colorMoonset, at, err)
	for _, level := range []struct {
		name       string
		elevation  float64
		dawn, dusk uint8
	}{
		{"Civil", astral.Civil, colorDawn, colorDusk},
		{"Nautical", astral.Nautical, colorNautical, colorNautical},
		{"Astronomical", astral.Astronomical, colorAstronomical, colorAstronomical},
	} {
		at, err = o.Dawn(t, level.elevation)
		add("Dawn ("+level.name+")", level.dawn, at, err)
		at, err = o.Dusk(t, level.elevation)
		add("Dusk ("+level.name+")", level.dusk, at, err)
	}
	r.daylight, err = o.Daylight(t)
	if err != nil {
		r.diagnose("Daylight", err)
		// Sunrise can still occur even when the following sunset is missing.
		at, err = o.Sunrise(t)
		add("Sunrise", colorSunrise, at, err)
	} else {
		add("Sunrise", colorSunrise, r.daylight.Start, nil)
		rahu := r.daylight.Rahukaalam()
		add("Rahukaalam Start", colorRahu, rahu.Start, nil)
		add("Rahukaalam End", colorRahu, rahu.End, nil)
	}
	r.night, err = o.Night(t)
	if err != nil {
		r.diagnose("Night-Time", err)
		at, err = o.Sunset(t)
		add("Sunset", colorSunset, at, err)
	} else {
		add("Sunset", colorSunset, r.night.Start, nil)
	}
	for _, period := range []struct {
		name      string
		calculate func(time.Time, astral.Direction) (astral.Interval, error)
		colors    periodColors
	}{
		{"Golden Hour", o.GoldenHour, goldenColors},
		{"Twilight", o.Twilight, twilightColors},
		{"Blue Hour", o.BlueHour, blueColors},
	} {
		for _, direction := range []astral.Direction{astral.Rising, astral.Setting} {
			colors := period.colors.rising
			side := "rising"
			if direction == astral.Setting {
				colors = period.colors.setting
				side = "setting"
			}
			span, err := period.calculate(t, direction)
			if err != nil {
				r.diagnose(period.name+" ("+side+")", err)
				continue
			}
			add(period.name+" Start", colors.start, span.Start, nil)
			add(period.name+" End", colors.end, span.End, nil)
		}
	}
	slices.SortStableFunc(r.events, func(a, b event) int { return a.t.Compare(b.t) })
	return r
}
