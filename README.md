# Astral

![Action](https://github.com/sj14/astral/workflows/Go/badge.svg)
[![Go Report Card](https://goreportcard.com/badge/github.com/sj14/astral)](https://goreportcard.com/report/github.com/sj14/astral)
[![Go Reference](https://pkg.go.dev/badge/github.com/sj14/astral/pkg/astral.svg)](https://pkg.go.dev/github.com/sj14/astral/pkg/astral)

Calculations for the position of the sun and moon.

This is a Go port of the Python [astral](https://github.com/sffjunkie/astral) package.

## Library

Use the observer's time zone to get events for the local calendar date:

```go
package main

import (
    "fmt"
    "log"
    "time"

    "github.com/sj14/astral/pkg/astral"
)

func main() {
    berlin := astral.Observer{Latitude: 52.52, Longitude: 13.405, Elevation: 34}
    loc, err := time.LoadLocation("Europe/Berlin")
    if err != nil {
        log.Fatal(err)
    }
    sunrise, err := berlin.Sunrise(time.Now().In(loc))
    if err != nil {
        log.Fatal(err)
    }
    fmt.Println(sunrise)
}
```

See the [migration guide](MIGRATION.md) for breaking changes, including the
meaning of `Night` and the new lunar phase scale. The project requires Go 1.25 or newer.

`Daylight` runs from sunrise to sunset, `Night` from sunset to sunrise, and
`CivilNight` from civil dusk to dawn. The first event must occur on the supplied
local date and the second on that date or the next. Near polar transitions,
check `errors.Is(err, astral.ErrNoEvent)` if an endpoint is missing.

```go
span, err := berlin.Daylight(time.Now().In(loc))
if err != nil {
    log.Fatal(err)
}
fmt.Println(span.Start, span.End, span.Duration())
fmt.Println(span.Rahukaalam())
```

`Interval.Rahukaalam` selects an eighth of the interval based on the weekday
at its start. It works for both daylight and night.

To calculate multiple angles at the same instant, reuse the returned `Position`:

```go
at := time.Now()
sun := berlin.SunPosition(at, astral.Apparent)
moon := berlin.MoonPosition(at)
fmt.Println(sun.Azimuth, sun.Elevation, sun.Zenith())
fmt.Println(moon.Azimuth, moon.Elevation, moon.Zenith())
```

Both positions use degrees. `astral.Apparent` includes atmospheric refraction
for the Sun; `astral.Geometric` excludes it.

For the Moon, `Moonrise` and `Moonset` return the first crossing of the upper
limb on the calendar date in the supplied `time.Time`'s location. They account
for observer height and standard horizon refraction. Check `ErrNoMoonrise`
and `ErrNoMoonset` when an event does not occur that day.

`MoonPosition` and `MoonPhase` use the supplied
instant. The angles describe the Moon's center as seen by the observer,
including parallax and excluding atmospheric refraction. These are approximate
calculations for modern dates. `JulianDay` and `MeanSiderealTime` are also
available for astronomical calculations.

`MoonPhase` returns a fraction of the lunar cycle in `[0, 1)`, with full moon at 0.5.

### Accuracy and limitations

Solar positions follow the NOAA solar calculator. Lunar coordinates use the
periodic terms in Meeus, *Astronomical Algorithms*, chapter 47, with a fixed
69.184-second TT−UTC offset for modern dates. Lunar phase uses an approximate
elongation formula. These models are intended for modern observations.

Rise and set times assume standard atmospheric refraction and an unobstructed
horizon adjusted for observer height. Weather and terrain can shift observed
times, particularly near grazing crossings. The millisecond search resolution
describes the numerical calculation; actual events can differ by minutes.

## CLI

The CLI displays a timeline of solar and lunar events.

![screenshot](screenshot.png)

### Installation

#### Homebrew

```text
brew install sj14/tap/astral
```

#### Manually

```text
go install github.com/sj14/astral/cmd/astral@latest
```

### Usage

```text
Usage of astral:
  -elev float
        Observer elevation in metres above sea level.
  -lat float
        Latitude of the observer. Northern latitudes should be positive.
  -long float
        Longitude of the observer. Eastern longitudes should be positive.
  -time string
        RFC3339 instant or YYYY-MM-DD at local noon (defaults to current time).
  -tz string
        IANA time zone for event dates and display, e.g. Europe/Berlin.
  -version
        Print version information of this release.
```

For a date such as `-time 2026-06-21`, Astral uses noon in the `-tz` zone
or the system's local zone if omitted. For an RFC 3339 instant, `-tz` converts it to the named
zone before choosing the calendar date and applies daylight saving rules.
Without `-tz`, Go can use the machine’s local daylight-saving rules when the
supplied offset matches the local zone. Missing events are omitted and unavailable
durations display as `n/a`.
Output to pipes and regular files is plain text. Set `NO_COLOR=1` to disable
colors in a terminal.

### Example

```text
$ astral -lat 51.58 -long 6.52 -tz Europe/Berlin -time 2021-04-30T19:12:11Z
Date/Time	Fri Apr 30 21:12:11 CEST 2021
Latitude	51.58
Longitude	6.52
Elevation	0

Daylight	14h48m11s
Night-Time	9h9m55s
Moon Phase	Waning Gibbous (0.64)

Apr 30 00:30 (-20:41)   Moonrise
Apr 30 01:31 (-19:41)   Midnight
Apr 30 03:39 (-17:32)   Dawn (Astronomical)
Apr 30 04:39 (-16:32)   Dawn (Nautical)
Apr 30 05:28 (-15:43)   Dawn (Civil)         Twilight Start    Blue Hour Start
Apr 30 05:43 (-15:28)   Golden Hour Start    Blue Hour End
Apr 30 06:07 (-15:04)   Sunrise              Twilight End
Apr 30 06:53 (-14:18)   Golden Hour End
Apr 30 08:12 (-13:00)   Moonset
Apr 30 11:40 (-09:31)   Rahukaalam Start
Apr 30 13:31 (-07:41)   Noon
Apr 30 13:31 (-07:40)   Rahukaalam End
Apr 30 20:09 (-01:02)   Golden Hour Start
Apr 30 20:55 (-00:16)   Sunset               Twilight Start
┈┈┈┈┈┈ 21:12 ┈┈┈┈┈┈┈┈   ┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈
Apr 30 21:19 (+00:07)   Golden Hour End      Blue Hour Start
Apr 30 21:34 (+00:22)   Dusk (Civil)         Twilight End      Blue Hour End
Apr 30 22:24 (+01:12)   Dusk (Nautical)
Apr 30 23:25 (+02:13)   Dusk (Astronomical)
```
