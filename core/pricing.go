package core

import "math"

func CalculatePrice(distance float64, class Class, occupancy float64) float64 {
	price := distance * 0.12
	if class == Business {
		price *= 2
	}
	if occupancy > 0.80 {
		price *= 1.25
	}
	return math.Round(price*100) / 100
}
