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

func calculateEvents(o astral.Observer, t time.Time, daylight astral.Interval, dayErr error) ([]event, []string) {
	events := []event{{t: t, current: true}}
	var diagnostics []string
	add := func(name string, color uint8, at time.Time, err error) {
		if err != nil {
			diagnostics = append(diagnostics, fmt.Sprintf("%s: %v", name, err))
			return
		}
		events = append(events, event{t: at, name: name, color: color})
	}
	add("Midnight", 0, o.Midnight(t), nil)
	add("Noon", 226, o.Noon(t), nil)
	at, err := o.Moonrise(t)
	add("Moonrise", 252, at, err)
	at, err = o.Moonset(t)
	add("Moonset", 244, at, err)
	at, err = o.Sunrise(t)
	add("Sunrise", 214, at, err)
	at, err = o.Sunset(t)
	add("Sunset", 208, at, err)
	for _, level := range []struct {
		name       string
		elevation  float64
		dawn, dusk uint8
	}{
		{"Civil", astral.Civil, 111, 250},
		{"Nautical", astral.Nautical, 247, 247},
		{"Astronomical", astral.Astronomical, 240, 240},
	} {
		at, err = o.Dawn(t, level.elevation)
		add("Dawn ("+level.name+")", level.dawn, at, err)
		at, err = o.Dusk(t, level.elevation)
		add("Dusk ("+level.name+")", level.dusk, at, err)
	}
	if dayErr != nil {
		diagnostics = append(diagnostics, fmt.Sprintf("Rahukaalam: %v", dayErr))
	} else {
		rahu := daylight.Rahukaalam()
		add("Rahukaalam Start", 99, rahu.Start, nil)
		add("Rahukaalam End", 99, rahu.End, nil)
	}
	for _, period := range []struct {
		name                                 string
		calculate                            func(time.Time, astral.Direction) (astral.Interval, error)
		riseStart, riseEnd, setStart, setEnd uint8
	}{
		{"Golden Hour", o.GoldenHour, 208, 226, 214, 111},
		{"Twilight", o.Twilight, 111, 214, 208, 250},
		{"Blue Hour", o.BlueHour, 111, 208, 111, 250},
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
				diagnostics = append(diagnostics, fmt.Sprintf("%s (%s): %v", period.name, side, err))
				continue
			}
			add(period.name+" Start", start, span.Start, nil)
			add(period.name+" End", end, span.End, nil)
		}
	}
	slices.SortStableFunc(events, func(a, b event) int { return a.t.Compare(b.t) })
	return events, diagnostics
}
