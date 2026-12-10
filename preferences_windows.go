package main

import (
	"encoding/json"
	"os"
	"path/filepath"

	"desktop-pet/internal/pet"
)

type preferences struct {
	Character pet.Character `json:"character"`
	Position  *point        `json:"position,omitempty"`
	Scale     int           `json:"scale"`
	Paused    bool          `json:"paused"`
}

func configurationPath() (string, error) {
	root, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(root, "DesktopPet", "settings.json"), nil
}

func readPreferences(path string) preferences {
	data, err := os.ReadFile(path)
	var saved preferences
	if err == nil {
		if err := json.Unmarshal(data, &saved); err != nil {
			saved = preferences{}
		}
	}
	if saved.Character != pet.Usagi && saved.Character != pet.Fish {
		saved.Character = pet.Usagi
	}
	switch saved.Scale {
	case 75, 100, 125, 150:
	default:
		saved.Scale = 100
	}
	return saved
}

func writePreferences(path string, saved preferences) error {
	data, err := json.MarshalIndent(saved, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	file, err := os.CreateTemp(dir, "settings-*.json")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	_, writeErr := file.Write(data)
	closeErr := file.Close()
	if writeErr != nil {
		return writeErr
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(file.Name(), path)
}
