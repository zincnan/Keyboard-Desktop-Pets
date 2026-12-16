package main

import (
	"bytes"
	_ "embed"
	"encoding/base64"
	"flag"
	"fmt"
	"html/template"
	"image"
	"image/png"
	"os"
	"path/filepath"

	"desktop-pet/internal/pet"
)

//go:embed gallery.html
var galleryHTML string

const previewWidth, previewHeight = 600, 455

type choice struct {
	ID, Name string
	Preview  template.URL
	draft    *accessoryDraft
}

func (c choice) accessoryID() string {
	if c.draft != nil {
		return pet.NoAccessory
	}
	return c.ID
}

type gallery struct {
	Character                           pet.Character
	Headwear, Eyewear, Facewear         []choice
	HasHeadwearDrafts, HasEyewearDrafts bool
}

func main() {
	out := flag.String("out", "tmp/previews/accessory-library.html", "output HTML file")
	headwearDir := flag.String("headwear-drafts", "", "optional directory with Usagi's headwear drafts for preview only")
	eyewearDir := flag.String("eyewear-drafts", "", "optional directory with Usagi's eyewear drafts for preview only")
	flag.Parse()
	if err := writeGallery(*out, *headwearDir, *eyewearDir); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Println(*out)
}

func writeGallery(path, headwearDir, eyewearDir string) error {
	headwearDrafts, err := loadDrafts(headwearDir, string(pet.Headwear))
	if err != nil {
		return err
	}
	eyewearDrafts, err := loadDrafts(eyewearDir, string(pet.Eyewear))
	if err != nil {
		return err
	}
	renderer, err := pet.NewRenderer(previewWidth, previewHeight)
	if err != nil {
		return err
	}
	var galleries []gallery
	for _, character := range pet.DesktopCharacters() {
		var headwear, eyewear []choice
		if character == pet.Usagi {
			headwear, eyewear = headwearDrafts, eyewearDrafts
		}
		page, err := buildGallery(renderer, character, headwear, eyewear)
		if err != nil {
			return err
		}
		galleries = append(galleries, page)
	}
	html, err := template.New("gallery").Parse(galleryHTML)
	if err != nil {
		return err
	}
	var output bytes.Buffer
	if err := html.Execute(&output, galleries); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}
	return os.WriteFile(path, output.Bytes(), 0644)
}

func buildGallery(renderer *pet.Renderer, character pet.Character, headwearDrafts, eyewearDrafts []choice) (gallery, error) {
	items, err := pet.Accessories(character)
	if err != nil {
		return gallery{}, err
	}
	page := gallery{
		Character:         character,
		Headwear:          []choice{{ID: pet.NoAccessory, Name: "头饰留空"}},
		Eyewear:           []choice{{ID: pet.NoAccessory, Name: "眼饰留空"}},
		Facewear:          []choice{{ID: pet.NoAccessory, Name: "脸饰留空"}},
		HasHeadwearDrafts: len(headwearDrafts) > 0,
		HasEyewearDrafts:  len(eyewearDrafts) > 0,
	}
	for _, item := range items {
		choice := choice{ID: item.ID, Name: item.Name("zh-CN")}
		switch item.Slot {
		case pet.Headwear:
			page.Headwear = append(page.Headwear, choice)
		case pet.Facewear:
			page.Facewear = append(page.Facewear, choice)
		case pet.Eyewear:
			if page.HasEyewearDrafts {
				choice.Name += "（现款）"
			}
			page.Eyewear = append(page.Eyewear, choice)
		}
	}
	page.Headwear, err = applyDrafts(page.Headwear, headwearDrafts)
	if err != nil {
		return gallery{}, err
	}
	page.Eyewear, err = applyDrafts(page.Eyewear, eyewearDrafts)
	if err != nil {
		return gallery{}, err
	}
	// Store each image only once. The offline gallery composes the three
	// layers in the same order as Renderer.Draw.
	for slot, items := range map[pet.AccessorySlot][]choice{pet.Headwear: page.Headwear, pet.Facewear: page.Facewear, pet.Eyewear: page.Eyewear} {
		for i := range items {
			entry := &items[i]
			var frame *image.RGBA
			if slot == pet.Headwear {
				frame, err = renderer.DrawOutfit(character, pet.Outfit{Headwear: entry.accessoryID()}, false)
			} else if entry.draft != nil {
				frame = image.NewRGBA(image.Rect(0, 0, previewWidth, previewHeight))
			} else if entry.ID == pet.NoAccessory {
				continue
			} else {
				frame, err = renderer.DrawAccessoryOverlay(character, entry.ID)
			}
			if err != nil {
				return gallery{}, err
			}
			if entry.draft != nil {
				frame = entry.draft.render(frame)
			}
			var buf bytes.Buffer
			if err := png.Encode(&buf, frame); err != nil {
				return gallery{}, err
			}
			entry.Preview = template.URL("data:image/png;base64," + base64.StdEncoding.EncodeToString(buf.Bytes()))
		}
	}
	return page, nil
}
