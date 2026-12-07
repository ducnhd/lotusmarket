package market

// Sector-rotation detection: count how many members of one sector move
// together on the same session. A sector-wide rally (e.g. every brokerage
// closing +6%) is a different event from one stock running on its own news,
// and breadth is what separates them. Nothing here predicts; it measures a
// pattern so it can be tested against history.

// BreadthFraction returns the share of a sector's members whose one-day return
// reached threshold (inclusive). Returns 0 for an empty sector.
func BreadthFraction(returns []float64, threshold float64) float64 {
	if len(returns) == 0 {
		return 0
	}
	up := 0
	for _, r := range returns {
		if r >= threshold {
			up++
		}
	}
	return float64(up) / float64(len(returns))
}

// BreadthSignal reports whether a session looks like a genuine sector rotation:
// a large enough share of a large enough sector moved together.
//
// minMembers exists because a two-name sector reaching "100% breadth" is one
// stock and a coincidence. Both bounds are inclusive.
func BreadthSignal(upFraction float64, members, minMembers int, minFraction float64) bool {
	if members < minMembers {
		return false
	}
	return upFraction >= minFraction
}
