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

The `astral` package provides the means to calculate the following times of the sun:

* dawn
* sunrise
* noon
* midnight
* sunset
* dusk
* daylight
* civil night
* twilight
* blue hour
* golden hour
* Rahukaalam

`observer.Rahukaalam(date)` returns the `Interval` shown in the CLI.
It divides daylight into eight equal parts and selects the 2nd, 7th, 5th,
6th, 4th, 3rd or 8th part from Monday through Sunday respectively.
`observer.NightRahukaalam(date)` applies the same rule from sunset to the
following sunrise, using the weekday of sunset.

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

### Migrating to the observer API

* Calculations that take an observer are now
  methods: `astral.Sunrise(berlin, date)` becomes `berlin.Sunrise(date)`.
* Replace `SunDirection` with `Direction` and use `astral.Rising` (the zero
  value) or `astral.Setting`. The numeric values changed. Use `astral.Civil`,
  `astral.Nautical` or `astral.Astronomical` for dawn and dusk.
* `Dawn` and `Dusk` now take signed elevations from −90° to 0°. Change
  `observer.Dawn(date, 6)` to `observer.Dawn(date, -6)`. The three constants
  above now equal −6, −12 and −18. Remove any negation when passing them
  to `TimeAtElevation`.
* `MoonPhase(at)` returns a `Phase`. Replace `MoonPhaseDescription(phase)`
  with `phase.String()` and use `float64(phase)` for numeric calculations.
* `errors.Is(err, astral.ErrNoEvent)` matches any missing solar or lunar
  crossing. Check specific errors first if you need to distinguish polar
  day or night from a date with only one crossing.
* `TimeAtElevation`, dawn, dusk, golden hour and blue hour measure the
  Sun's center relative to the horizontal, as `SunPosition` does. Sunrise and
  sunset still account for the dip of the horizon at the observer’s height.
* `TimeAtElevation` accepts elevations from −90° to 90°. For the old 166°
  shorthand, use 14° and `astral.Setting`.
* Call `observer.Validate()` before using untrusted coordinates. Event methods
  that return errors also validate the observer. `Noon`, `Midnight` and the
  position methods assume valid input.
* Daylight, night, twilight, golden hour and blue hour now return an
  `Interval` and an error. For example:

```go
morning, err := berlin.GoldenHour(time.Now().In(loc), astral.Rising)
if err != nil {
    log.Fatal(err)
}
fmt.Println(morning.Start, morning.End, morning.Duration())
```

`Daylight` pairs sunrise on the requested date with the following sunset.
`SunsetToSunrise` measures the CLI's night interval. `CivilNight` (formerly `Night`) measures civil
dusk to the following civil dawn. Each interval can cross midnight.

For the Moon, `Moonrise` and `Moonset` return the first crossing of the upper
limb on the calendar date in the supplied `time.Time`'s location. They account
for observer height and standard horizon refraction. Check `ErrNoMoonrise`
and `ErrNoMoonset` when an event does not occur that day.

`MoonPosition` and `MoonPhase` use the supplied
instant. The angles describe the Moon's center as seen by the observer,
including parallax and excluding atmospheric refraction. These are approximate
calculations for modern dates. `JulianDay` and `MeanSiderealTime` are also
available for astronomical calculations.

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
Moon Phase	Waning Gibbous (17.96)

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
