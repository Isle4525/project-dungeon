package transport

import "math"

func normalize(dx, dy float64) (float64, float64) {

	length := math.Hypot(dx, dy)
	if length == 0 {
		return 0, 0
	}
	return dx / length, dy / length

}
