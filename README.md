# Astral

![Action](https://github.com/sj14/astral/workflows/Go/badge.svg)
[![Go Report Card](https://goreportcard.com/badge/github.com/sj14/astral)](https://goreportcard.com/report/github.com/sj14/astral)
[![GoDoc](https://godoc.org/github.com/sj14/astral?status.png)](https://godoc.org/github.com/sj14/astral)

Calculations for the position of the sun and moon.

This is a Go port of the Python [astral](https://github.com/sffjunkie/astral) package.

The `astral` package provides the means to calculate the following times of the sun:

* dawn
* sunrise
* noon
* midnight
* sunset
* dusk
* daylight
* night
* twilight
* blue hour
* golden hour
* ~~rahukaalam~~ TODO

plus solar azimuth and elevation at a specific latitude/longitude.
`TimeAtElevation` includes atmospheric refraction by default. Use
`TimeAtElevationWithRefraction` with `false` for geometric elevation.

For the Moon, `Moonrise` and `Moonset` return the first crossing of the upper
limb on the calendar date in the supplied `time.Time`'s location. They account
for observer height and standard horizon refraction. Check `ErrNoMoonrise`
and `ErrNoMoonset` when an event does not occur that day.

`MoonAzimuth`, `MoonElevation`, `MoonZenith` and `MoonPhase` use the supplied
instant. The angles describe the Moon's center as seen by the observer,
including parallax and excluding atmospheric refraction. These are approximate
calculations for modern dates. `JulianDay` and `MeanSiderealTime` are also
available for astronomical calculations.

## CLI

Besides the package for usage in you own programs, we also provide a tool for showing the data.

![screenshot](screenshot.png)

### Installation

#### Homebrew

```text
brew install sj14/tap/astral
```

#### Manually

```text
go get -u github.com/sj14/astral/cmd/astral
```

### Usage

```text
Usage of astral:
  -elev float
        Elevation and/or distance to nearest obscuring feature in metres above/below the location.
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

Daylight	14h48m11s
Night-Time	9h9m55s
Moon Phase	Waning Gibbous (17.96292234810768)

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
