# Migrating to the observer API

* Calculations that take an observer are now
  methods: `astral.Sunrise(berlin, date)` becomes `berlin.Sunrise(date)`.
* Replace `SunDirection` with `Direction` and use `astral.Rising` (the zero
  value) or `astral.Setting`. Direction now has a boolean underlying type. Replace numeric conversions with named constants. Use `astral.Civil`,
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
**Check existing calls to `Night` carefully:** `Night` now measures sunset to sunrise,
replacing `SunsetToSunrise`. For the earlier meaning of `Night` (civil dusk to
civil dawn), call `CivilNight`. These intervals end on the same or following local date.

## Phase and Rahukaalam

`MoonPhase` and the CLI now express phase as a fraction of a cycle in `[0, 1)`.
Divide stored values on the old 28-point scale by 28. New moon is 0, first
quarter 0.25, full moon 0.5 and last quarter 0.75.

Replace `observer.Rahukaalam(date)` with `observer.Daylight(date)` followed by
`span.Rahukaalam()` after checking the error. For `observer.NightRahukaalam(date)`,
use `observer.Night(date)` in the same way.

## CLI

Missing events are omitted without a diagnostic. Unavailable durations show
`n/a`. Pass `-tz` to select the same time zone on every machine.
