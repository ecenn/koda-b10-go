package circle

import "math"

func area(r float64) (out float64) {
	out = r * r * math.Pi
	return out
}

func circumference(r float64) (out float64) {
	out = 2 * r * math.Pi
	return out
}

func Circle(r float64) (outA, outC float64) {
	outA = area(r)
	outC = circumference(r)
	return outA, outC
}
