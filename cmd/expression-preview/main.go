package main

import (
	"bytes"
	_ "embed"
	"encoding/base64"
	"flag"
	"fmt"
	"html/template"
	"image/png"
	"os"
	"path/filepath"

	"desktop-pet/internal/pet"
)

//go:embed gallery.html
var galleryHTML string

type galleryCard struct {
	pet.Expression
	Preview template.URL
}

type gallerySection struct {
	Character pet.Character
	Cards     []galleryCard
}

func main() {
	out := flag.String("out", "tmp/previews/expression-library.html", "output HTML file")
	flag.Parse()
	if err := writeGallery(*out); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Println(*out)
}

func writeGallery(path string) error {
	renderer, err := pet.NewRenderer(900, 682)
	if err != nil {
		return err
	}
	var sections []gallerySection
	for _, character := range pet.DesktopCharacters() {
		profiles, err := pet.Expressions(character)
		if err != nil {
			return err
		}
		section := gallerySection{Character: character, Cards: make([]galleryCard, 0, len(profiles))}
		for _, profile := range profiles {
			frame, err := renderer.DrawExpression(character, profile.ID)
			if err != nil {
				return err
			}
			var image bytes.Buffer
			if err := png.Encode(&image, frame); err != nil {
				return err
			}
			url := "data:image/png;base64," + base64.StdEncoding.EncodeToString(image.Bytes())
			section.Cards = append(section.Cards, galleryCard{Expression: profile, Preview: template.URL(url)})
		}
		sections = append(sections, section)
	}
	page, err := template.New("gallery").Parse(galleryHTML)
	if err != nil {
		return err
	}
	var output bytes.Buffer
	if err := page.Execute(&output, sections); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}
	return os.WriteFile(path, output.Bytes(), 0644)
}
