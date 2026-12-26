// Package astral estimates solar and lunar positions and event times for modern dates.
//
// Event functions use the calendar date and location of their time.Time argument.
// Position and phase functions use the instant it represents. Choose a location
// near the observer for local event times, including daylight saving changes.
//
// Sunrise and sunset account for standard atmospheric refraction and observer
// height. Actual conditions can shift observed times, especially near the poles.
// Use errors.Is(err, ErrNoEvent) for any missing crossing. More specific
// errors include ErrAlwaysAbove,
// ErrAlwaysBelow, ErrElevationNotReached, ErrNoMoonrise and ErrNoMoonset.
package astral
