package main

import (
	"encoding/json"
	"os"
	"path/filepath"

	"desktop-pet/internal/pet"
)

type preferences struct {
	Office    officeSettings               `json:"office,omitempty"`
	Character pet.Character                `json:"character"`
	Position  *point                       `json:"position,omitempty"`
	Scale     int                          `json:"scale"`
	Paused    bool                         `json:"paused"`
	Language  language                     `json:"language"`
	MenuStyle menuStyle                    `json:"menu_style"`
	Outfits   map[pet.Character]pet.Outfit `json:"outfits,omitempty"`
}

const (
	minScale = 25
	maxScale = 300
)

func validScale(scale int) bool { return scale >= minScale && scale <= maxScale }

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
	if !saved.Character.Selectable() {
		saved.Character = pet.Usagi
	}
	if !validScale(saved.Scale) {
		saved.Scale = 100
	}
	if _, ok := translations[saved.Language]; !ok {
		saved.Language = defaultLanguage
	}
	if !saved.MenuStyle.valid() {
		saved.MenuStyle = styleWarm
	}
	for character, outfit := range saved.Outfits {
		saved.Outfits[character] = pet.NormalizeOutfit(character, outfit)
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
