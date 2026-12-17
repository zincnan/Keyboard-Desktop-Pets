package pet

import (
	"bytes"
	"embed"
	"encoding/json"
	"fmt"
	"image"
	"image/png"
	"io"
	"maps"
	"path/filepath"
	"sync"
)

type AccessorySlot string

const (
	Headwear      AccessorySlot = "headwear"
	Eyewear       AccessorySlot = "eyewear"
	Facewear      AccessorySlot = "facewear"
	AutoAccessory               = "auto"
	NoAccessory                 = "none"
)

type Outfit struct {
	Headwear string `json:"headwear,omitempty"`
	Eyewear  string `json:"eyewear,omitempty"`
	Facewear string `json:"facewear,omitempty"`
}

type Accessory struct {
	ID           string            `json:"id"`
	Slot         AccessorySlot     `json:"slot"`
	Names        map[string]string `json:"names"`
	Sprite       string            `json:"sprite"`
	Bounds       [4]int            `json:"bounds"`
	BehindUntilY int               `json:"behind_until_y"`
	BehindBelowY int               `json:"behind_below_y"`
	BrimDrop     int               `json:"brim_drop,omitempty"`
	CoversAboveY int               `json:"covers_above_y"`
	Auto         bool              `json:"auto"`
	sprite       image.Image
}

func (a Accessory) Name(language string) string {
	if name := a.Names[language]; name != "" {
		return name
	}
	return a.Names["en"]
}

type accessoryPack struct {
	Version       int         `json:"version"`
	Character     Character   `json:"character"`
	MusicHeadwear string      `json:"music_headwear"`
	Items         []Accessory `json:"accessories"`
	byID          map[string]Accessory
	autoHeadwear  []string
	autoEyewear   []string
	autoFacewear  []string
}

//go:embed assets/accessories/*.json assets/accessories/*.png
var accessoryAssets embed.FS

var loadUsagiAccessories = accessoryLoader(Usagi, nil)
var accessoryLoaders = map[Character]func() (*accessoryPack, error){
	Usagi:     loadUsagiAccessories,
	Hachiware: accessoryLoader(Hachiware, loadUsagiAccessories),
	Chiikawa:  accessoryLoader(Chiikawa, loadUsagiAccessories),
}

func accessoryLoader(character Character, source func() (*accessoryPack, error)) func() (*accessoryPack, error) {
	return sync.OnceValues(func() (*accessoryPack, error) {
		data, err := accessoryAssets.ReadFile("assets/accessories/" + string(character) + ".json")
		if err != nil {
			return nil, err
		}
		var shared map[string]Accessory
		if source != nil {
			base, err := source()
			if err != nil {
				return nil, err
			}
			shared = base.byID
		}
		pack, err := decodeAccessories(data, character, shared)
		if err != nil {
			return nil, fmt.Errorf("load %s accessory library: %w", character, err)
		}
		return pack, nil
	})
}

func decodeAccessories(data []byte, character Character, shared map[string]Accessory) (*accessoryPack, error) {
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	var pack accessoryPack
	if err := decoder.Decode(&pack); err != nil {
		return nil, err
	}
	if err := decoder.Decode(new(any)); err != io.EOF {
		return nil, fmt.Errorf("expected exactly one accessory pack")
	}
	if pack.Version != 1 || pack.Character != character {
		return nil, fmt.Errorf("unsupported pack version %d or character %q", pack.Version, pack.Character)
	}
	pack.byID = make(map[string]Accessory, len(pack.Items))
	pack.autoFacewear = []string{NoAccessory}
	pack.autoHeadwear, pack.autoEyewear = []string{NoAccessory}, []string{NoAccessory}
	for i, item := range pack.Items {
		// A hat may need character-specific ear cutouts while sharing its menu entry.
		if base, found := shared[item.ID]; found && item.Slot == "" {
			item.Slot, item.Names, item.Auto = base.Slot, base.Names, base.Auto
			if item.Sprite == "" {
				item.Sprite, item.sprite = base.Sprite, base.sprite
			}
		}
		if item.ID == "" || item.ID == AutoAccessory || item.ID == NoAccessory || item.Names["en"] == "" {
			return nil, fmt.Errorf("accessory %d needs a unique ID and English name", i+1)
		}
		if _, found := pack.byID[item.ID]; found {
			return nil, fmt.Errorf("duplicate accessory ID %q", item.ID)
		}
		if item.Slot != Headwear && item.Slot != Eyewear && item.Slot != Facewear {
			return nil, fmt.Errorf("accessory %q has an unsupported slot %q", item.ID, item.Slot)
		}
		x, y, width, height := item.Bounds[0], item.Bounds[1], item.Bounds[2], item.Bounds[3]
		if x < sceneLeft || y < 0 || width < 1 || height < 1 || width > sceneWidth-x || height > tableTop-y {
			return nil, fmt.Errorf("accessory %q is outside the visible area above the desk", item.ID)
		}
		if item.BehindUntilY != 0 && item.BehindBelowY != 0 {
			return nil, fmt.Errorf("accessory %q specifies both rear layer directions", item.ID)
		}
		for _, split := range [...]int{item.BehindUntilY, item.BehindBelowY} {
			if split != 0 && (item.Slot != Headwear || split <= y || split >= y+height) {
				return nil, fmt.Errorf("accessory %q has an invalid rear layer boundary", item.ID)
			}
		}
		if item.BrimDrop != 0 && (item.BehindBelowY == 0 || item.BrimDrop < 0 || item.BrimDrop > y+height-item.BehindBelowY) {
			return nil, fmt.Errorf("accessory %q has an invalid brim drop", item.ID)
		}
		if edge := item.CoversAboveY; edge != 0 && (item.Slot != Headwear || edge <= y || edge >= y+height) {
			return nil, fmt.Errorf("accessory %q has an invalid crown coverage boundary", item.ID)
		}
		if filepath.Base(item.Sprite) != item.Sprite || filepath.Ext(item.Sprite) != ".png" {
			return nil, fmt.Errorf("accessory %q needs a PNG filename", item.ID)
		}
		if item.sprite == nil {
			stream, err := accessoryAssets.Open("assets/accessories/" + item.Sprite)
			if err != nil {
				return nil, fmt.Errorf("open accessory %q: %w", item.ID, err)
			}
			item.sprite, err = png.Decode(stream)
			stream.Close()
			if err != nil {
				return nil, fmt.Errorf("decode accessory %q: %w", item.ID, err)
			}
		}
		pack.Items[i] = item
		pack.byID[item.ID] = item
		if item.Auto {
			switch item.Slot {
			case Headwear:
				pack.autoHeadwear = append(pack.autoHeadwear, item.ID)
			case Facewear:
				pack.autoFacewear = append(pack.autoFacewear, item.ID)
			case Eyewear:
				pack.autoEyewear = append(pack.autoEyewear, item.ID)
			}
		}
	}
	if pack.byID[pack.MusicHeadwear].Slot != Headwear {
		return nil, fmt.Errorf("music headwear %q must be a headwear accessory", pack.MusicHeadwear)
	}
	return &pack, nil
}

func Accessories(character Character) ([]Accessory, error) {
	load := accessoryLoaders[character]
	if load == nil {
		return nil, nil
	}
	pack, err := load()
	if err != nil {
		return nil, err
	}
	items := append([]Accessory(nil), pack.Items...)
	for i := range items {
		items[i].Names = maps.Clone(items[i].Names)
	}
	return items, nil
}

func NormalizeOutfit(character Character, outfit Outfit) Outfit {
	load := accessoryLoaders[character]
	if load == nil {
		return Outfit{}
	}
	pack, err := load()
	if err != nil {
		return Outfit{}
	}
	return pack.normalize(outfit)
}

func (p *accessoryPack) normalize(o Outfit) Outfit {
	return Outfit{Headwear: p.selection(Headwear, o.Headwear), Eyewear: p.selection(Eyewear, o.Eyewear), Facewear: p.selection(Facewear, o.Facewear)}
}

// Set replaces one slot, preserving the other two selections.
func (o *Outfit) Set(slot AccessorySlot, id string) {
	switch slot {
	case Headwear:
		o.Headwear = id
	case Eyewear:
		o.Eyewear = id
	case Facewear:
		o.Facewear = id
	}
}

func (p *accessoryPack) selection(slot AccessorySlot, id string) string {
	if id == AutoAccessory || p.byID[id].Slot == slot {
		return id
	}
	return NoAccessory
}
