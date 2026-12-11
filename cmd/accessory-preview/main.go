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

const previewWidth, previewHeight = 600, 455

type choice struct {
	ID, Name string
	draft    *accessoryDraft
}

func (c choice) accessoryID() string {
	if c.draft != nil {
		return pet.NoAccessory
	}
	return c.ID
}

type sample struct {
	Headwear, Eyewear choice
	Preview           template.URL
}

type gallery struct {
	Headwear, Eyewear                   []choice
	Samples                             []sample
	HasHeadwearDrafts, HasEyewearDrafts bool
}

func main() {
	out := flag.String("out", "tmp/previews/accessory-library.html", "output HTML file")
	headwearDir := flag.String("headwear-drafts", "", "optional directory with headwear drafts for preview only")
	eyewearDir := flag.String("eyewear-drafts", "", "optional directory with eyewear drafts for preview only")
	flag.Parse()
	if err := writeGallery(*out, *headwearDir, *eyewearDir); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Println(*out)
}

func writeGallery(path, headwearDir, eyewearDir string) error {
	items, err := pet.Accessories(pet.Usagi)
	if err != nil {
		return err
	}
	headwearDrafts, err := loadDrafts(headwearDir, string(pet.Headwear))
	if err != nil {
		return err
	}
	eyewearDrafts, err := loadDrafts(eyewearDir, string(pet.Eyewear))
	if err != nil {
		return err
	}
	page := gallery{
		Headwear:          []choice{{ID: pet.NoAccessory, Name: "头饰留空"}},
		Eyewear:           []choice{{ID: pet.NoAccessory, Name: "眼饰留空"}},
		HasHeadwearDrafts: len(headwearDrafts) > 0,
		HasEyewearDrafts:  len(eyewearDrafts) > 0,
	}
	for _, item := range items {
		choice := choice{ID: item.ID, Name: item.Name("zh-CN")}
		if item.Slot == pet.Headwear {
			page.Headwear = append(page.Headwear, choice)
		} else {
			if page.HasEyewearDrafts {
				choice.Name += "（现款）"
			}
			page.Eyewear = append(page.Eyewear, choice)
		}
	}
	page.Headwear, err = applyDrafts(page.Headwear, headwearDrafts)
	if err != nil {
		return err
	}
	page.Eyewear, err = applyDrafts(page.Eyewear, eyewearDrafts)
	if err != nil {
		return err
	}
	renderer, err := pet.NewRenderer(previewWidth, previewHeight)
	if err != nil {
		return err
	}
	for _, hat := range page.Headwear {
		for _, glasses := range page.Eyewear {
			frame, err := renderer.DrawUsagiOutfit(pet.Outfit{Headwear: hat.accessoryID(), Eyewear: glasses.accessoryID()}, false)
			if err != nil {
				return err
			}
			for _, draft := range []*accessoryDraft{hat.draft, glasses.draft} {
				if draft != nil {
					frame = draft.render(frame)
				}
			}
			var imageBuffer bytes.Buffer
			if err := png.Encode(&imageBuffer, frame); err != nil {
				return err
			}
			url := "data:image/png;base64," + base64.StdEncoding.EncodeToString(imageBuffer.Bytes())
			page.Samples = append(page.Samples, sample{hat, glasses, template.URL(url)})
		}
	}
	html, err := template.New("gallery").Parse(galleryHTML)
	if err != nil {
		return err
	}
	var output bytes.Buffer
	if err := html.Execute(&output, page); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}
	return os.WriteFile(path, output.Bytes(), 0644)
}
