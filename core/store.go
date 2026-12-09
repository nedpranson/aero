package core

import (
	"encoding/json"
	"errors"
	"os"
)

func loadState(path string) (State, error) {
	var state State

	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return state, nil
	}
	if err != nil {
		return State{}, err
	}

	err = json.Unmarshal(data, &state)
	if err != nil {
		return State{}, err
	}

	return state, nil
}

func saveState(path string, state State) error {
	data, err := json.MarshalIndent(state, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(path, append(data, '\n'), 0o600)
}
