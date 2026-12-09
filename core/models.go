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

type State struct {
	Aircraft []Aircraft `json:"aircraft"`
}
