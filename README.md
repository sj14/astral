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
    sunrise, err := astral.Sunrise(berlin, time.Now().In(loc))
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

To calculate multiple angles at the same instant, reuse the returned `Position`:

```go
at := time.Now()
sun := astral.SunPosition(berlin, at, astral.Apparent)
moon := astral.MoonPosition(berlin, at)
fmt.Println(sun.Azimuth, sun.Elevation, sun.Zenith())
fmt.Println(moon.Azimuth, moon.Elevation, moon.Zenith())
```

`SunPosition` replaces `Azimuth`, `Elevation`, `Zenith` and `ZenithAndAzimuth`.
`MoonPosition` replaces `MoonAzimuth`, `MoonElevation` and `MoonZenith`.
Both return angles in degrees. Use `astral.Apparent` for solar elevation
with atmospheric refraction or `astral.Geometric` to exclude it.

`TimeAtElevation` replaces both previous elevation-time functions, including
`TimeAtElevationWithRefraction`. Move the date before the elevation and pass
`astral.Apparent` to preserve the old default:

```go
crossing, err := astral.TimeAtElevation(berlin, time.Now().In(loc), 6, astral.SunDirectionRising, astral.Apparent)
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
        Day/time used for the calculation (defaults to current time).
  -version
        Print version information of this release.
```

### Example

```text
$ astral -lat 51.58 -long 6.52
Date/Time	Fri Apr 30 21:12:11 CEST 2021
Latitude	51.58
Longitude	6.52
Elevation	0

Daylight	14h48m10s
Night-Time	9h9m55s
Moon Phase	Waning Gibbous (17.96)

Apr 30 03:39 (-17:32)   Dawn (Astronomical)
Apr 30 04:39 (-16:32)   Dawn (Nautical)
Apr 30 05:28 (-15:43)   Dawn (Civil)         Twilight Start    Blue Hour Start
Apr 30 05:43 (-15:28)   Golden Hour Start                      Blue Hour End
Apr 30 06:07 (-15:04)   Sunrise              Twilight End
Apr 30 06:53 (-14:18)   Golden Hour End
Apr 30 13:31 (-07:41)   Noon
Apr 30 20:09 (-01:02)   Golden Hour Start
Apr 30 20:55 (-00:16)   Sunset               Twilight Start
┈┈┈┈┈┈ 21:12 ┈┈┈┈┈┈┈┈   ┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈
Apr 30 21:19 (+00:07)   Golden Hour End                        Blue Hour Start
Apr 30 21:34 (+00:22)   Dusk (Civil)         Twilight End      Blue Hour End
Apr 30 22:24 (+01:12)   Dusk (Nautical)
Apr 30 23:25 (+02:13)   Dusk (Astronomical)
May  1 01:31 (+04:18)   Midnight
```
