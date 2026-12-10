package core

import "fmt"

const seatLetters = "ABCDEF"

func assignSeat(aircraft Aircraft, class Class, used map[string]bool) (string, error) {
	start, end := classSeatRange(aircraft, class)
	for index := start; index < end; index++ {
		if seat := seatLabel(index); !used[seat] {
			return seat, nil
		}
	}
	return "", fmt.Errorf("no %s seats available", class)
}

func classSeatRange(aircraft Aircraft, class Class) (int, int) {
	if class == Business {
		return 0, aircraft.BusinessSeats
	}
	return aircraft.BusinessSeats, aircraft.TotalSeats()
}

func seatLabel(index int) string {
	return fmt.Sprintf("%d%c", index/len(seatLetters)+1, seatLetters[index%len(seatLetters)])
}
