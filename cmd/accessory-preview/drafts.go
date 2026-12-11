package main

import (
	"encoding/json"
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"slices"

	"desktop-pet/internal/pet"

	"golang.org/x/image/draw"
)

type accessoryDraft struct {
	sprite       image.Image
	bounds       image.Rectangle
	replaces     string
	behindBelowY int
}

func loadDrafts(dir, slot string) ([]choice, error) {
	if dir == "" {
		return nil, nil
	}
	data, err := os.ReadFile(filepath.Join(dir, "drafts.json"))
	if err != nil {
		return nil, err
	}
	var entries []struct {
		Name         string
		File         string
		Bounds       [4]int
		Replaces     string
		BehindBelowY int
	}
	if err := json.Unmarshal(data, &entries); err != nil {
		return nil, fmt.Errorf("parse %s drafts: %w", slot, err)
	}
	drafts := make([]choice, 0, len(entries))
	for i, entry := range entries {
		x, y, w, h := entry.Bounds[0], entry.Bounds[1], entry.Bounds[2], entry.Bounds[3]
		if entry.Name == "" || w <= 0 || h <= 0 || x < 0 || y < 0 || w > previewWidth-x || h > previewHeight-y {
			return nil, fmt.Errorf("%s draft %d needs a name and valid bounds on the %d × %d preview", slot, i+1, previewWidth, previewHeight)
		}
		if split := entry.BehindBelowY; split != 0 && (slot != string(pet.Headwear) || split <= y || split >= y+h) {
			return nil, fmt.Errorf("%s draft %q has an invalid rear brim boundary", slot, entry.Name)
		}
		if filepath.Base(entry.File) != entry.File || filepath.Ext(entry.File) != ".png" {
			return nil, fmt.Errorf("%s draft %q needs a PNG filename", slot, entry.Name)
		}
		stream, err := os.Open(filepath.Join(dir, entry.File))
		if err != nil {
			return nil, err
		}
		sprite, err := png.Decode(stream)
		stream.Close()
		if err != nil {
			return nil, fmt.Errorf("decode %s draft %q: %w", slot, entry.Name, err)
		}
		drafts = append(drafts, choice{
			ID:   fmt.Sprintf("%s-draft-%d", slot, i+1),
			Name: entry.Name,
			draft: &accessoryDraft{
				sprite: sprite, bounds: image.Rect(x, y, x+w, y+h),
				replaces: entry.Replaces, behindBelowY: entry.BehindBelowY,
			},
		})
	}
	return drafts, nil
}

func (d *accessoryDraft) render(frame *image.RGBA) *image.RGBA {
	if d.behindBelowY == 0 {
		draw.ApproxBiLinear.Scale(frame, d.bounds, d.sprite, d.sprite.Bounds(), draw.Over, nil)
		return frame
	}
	// A brim that wraps around the head can show its front edge above the forehead
	// and let the character occlude the rear edge at the temples.
	sprite := image.NewRGBA(d.bounds)
	draw.ApproxBiLinear.Scale(sprite, d.bounds, d.sprite, d.sprite.Bounds(), draw.Src, nil)
	front, back := d.bounds, d.bounds
	front.Max.Y, back.Min.Y = d.behindBelowY, d.behindBelowY
	result := image.NewRGBA(frame.Bounds())
	draw.Draw(result, back, sprite, back.Min, draw.Src)
	draw.Draw(result, frame.Bounds(), frame, frame.Bounds().Min, draw.Over)
	draw.Draw(result, front, sprite, front.Min, draw.Over)
	return result
}

func applyDrafts(items, drafts []choice) ([]choice, error) {
	for _, entry := range drafts {
		replaces := entry.draft.replaces
		if replaces == "" {
			items = append(items, entry)
			continue
		}
		index := slices.IndexFunc(items, func(item choice) bool {
			return item.ID == replaces && item.ID != pet.NoAccessory && item.draft == nil
		})
		if index < 0 {
			return nil, fmt.Errorf("draft %q cannot replace unknown accessory %q", entry.Name, replaces)
		}
		items[index] = entry
	}
	return items, nil
}
