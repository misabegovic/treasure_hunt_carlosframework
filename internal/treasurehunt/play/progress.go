package play

import "math"

// progress is how far along a route someone is, for the route bar.
type progress struct {
	Solved, Total, Percent int
	// Step is the percentage rounded to tens, the bar's fill class: the
	// CSP drops a style attribute, so the width comes from a class.
	Step int
}

func newProgress(solved, total int) progress {
	if total <= 0 {
		return progress{Solved: solved}
	}
	percent := int(math.Round(float64(solved) / float64(total) * 100))
	return progress{Solved: solved, Total: total, Percent: percent,
		Step: int(math.Round(float64(percent)/10)) * 10}
}
