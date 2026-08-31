package service

import "time"

// timeAfterShort bounds tests that must prove termination rather than hang the
// whole suite when they regress.
func timeAfterShort() <-chan time.Time {
	return time.After(2 * time.Second)
}
