package astral

import (
	"errors"
	"fmt"
)

var (
	// ErrNoEvent matches all missing crossings via errors.Is.
	ErrNoEvent = errors.New("no event on the specified date")
	// ErrAlwaysBelow means the sun stays below the apparent horizon.
	ErrAlwaysBelow = fmt.Errorf("%w: sun is always below the horizon", ErrNoEvent)
	// ErrAlwaysAbove means the sun stays above the apparent horizon.
	ErrAlwaysAbove = fmt.Errorf("%w: sun is always above the horizon", ErrNoEvent)

	// ErrElevationNotReached means the sun does not cross a required elevation
	// other than the apparent horizon. Use errors.Is to check for it.
	ErrElevationNotReached = fmt.Errorf("%w: unreachable solar elevation", ErrNoEvent)
)

// ErrNoMoonrise and ErrNoMoonset indicate that the corresponding event
// does not occur on the requested calendar date.
var (
	ErrNoMoonrise = fmt.Errorf("%w: no moonrise", ErrNoEvent)
	ErrNoMoonset  = fmt.Errorf("%w: no moonset", ErrNoEvent)
)
