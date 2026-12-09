package core

type Aircraft struct {
	ID              string  `json:"id"`
	Model           string  `json:"model"`
	EconomySeats    int     `json:"economySeats"`
	BusinessSeats   int     `json:"businessSeats"`
	FuelConsumption float64 `json:"fuelConsumption"`
	MaxRange        float64 `json:"maxRange"`
}

func (a Aircraft) TotalSeats() int {
	return a.EconomySeats + a.BusinessSeats
}

type Flight struct {
	Number     string  `json:"number"`
	From       string  `json:"from"`
	To         string  `json:"to"`
	Distance   float64 `json:"distance"`
	Date       string  `json:"date"`
	Time       string  `json:"time"`
	AircraftID string  `json:"aircraftID"`
}

type State struct {
	Aircraft []Aircraft `json:"aircraft"`
	Flights  []Flight   `json:"flights"`
}
