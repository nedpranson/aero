package core

import "strings"

type FlightRevenue struct {
	FlightNumber string
	Route        string
	Revenue      float64
}

type RoutePopularity struct {
	From     string
	To       string
	Bookings int
}

type PassengerFrequency struct {
	Passenger Passenger
	Flights   int
}

type Statistics struct {
	MostProfitableFlight  *FlightRevenue
	MostPopularRoute      *RoutePopularity
	AverageOccupancy      float64
	TotalRevenue          float64
	MostFrequentPassenger *PassengerFrequency
}

func (a *Airline) Statistics() Statistics {
	var stats Statistics
	revenue := make(map[string]float64)
	routes := make(map[string]int)
	passengerFlights := make(map[string]map[string]bool)
	totalCapacity, totalOccupied := 0, 0

	for _, flight := range a.state.Flights {
		aircraftIndex := a.aircraftIndex(flight.AircraftID)
		if aircraftIndex >= 0 {
			totalCapacity += a.state.Aircraft[aircraftIndex].TotalSeats()
		}
	}

	for _, reservation := range a.state.Reservations {
		stats.TotalRevenue += reservation.Price

		flightIndex := a.flightIndex(reservation.FlightNumber)
		if flightIndex < 0 {
			continue
		}
		flight := a.state.Flights[flightIndex]
		totalOccupied++
		revenue[flight.Number] += reservation.Price
		routes[routeKey(flight)]++

		passengerKey := strings.ToUpper(reservation.PassengerDocument)
		if passengerFlights[passengerKey] == nil {
			passengerFlights[passengerKey] = make(map[string]bool)
		}
		passengerFlights[passengerKey][strings.ToUpper(flight.Number)] = true
	}

	for _, flight := range a.state.Flights {
		value, ok := revenue[flight.Number]
		if ok && (stats.MostProfitableFlight == nil || value > stats.MostProfitableFlight.Revenue) {
			stats.MostProfitableFlight = &FlightRevenue{
				FlightNumber: flight.Number,
				Route:        flight.From + " -> " + flight.To,
				Revenue:      value,
			}
		}

		count := routes[routeKey(flight)]
		if count > 0 && (stats.MostPopularRoute == nil || count > stats.MostPopularRoute.Bookings) {
			stats.MostPopularRoute = &RoutePopularity{
				From:     flight.From,
				To:       flight.To,
				Bookings: count,
			}
		}
	}

	if totalCapacity > 0 {
		stats.AverageOccupancy = float64(totalOccupied) / float64(totalCapacity)
	}

	for _, passenger := range a.state.Passengers {
		flights := len(passengerFlights[strings.ToUpper(passenger.DocumentNumber)])
		if flights > 0 && (stats.MostFrequentPassenger == nil || flights > stats.MostFrequentPassenger.Flights) {
			stats.MostFrequentPassenger = &PassengerFrequency{
				Passenger: passenger,
				Flights:   flights,
			}
		}
	}

	return stats
}

func routeKey(flight Flight) string {
	return strings.ToLower(flight.From) + "\x00" + strings.ToLower(flight.To)
}
