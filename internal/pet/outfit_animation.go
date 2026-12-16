package pet

import "time"

type outfitAnimation struct {
	pack                                               *accessoryPack
	selection, automatic                               Outfit
	nextHeadwear, nextEyewear, nextFacewear, nextMusic time.Time
	musicStart, musicEnd                               time.Time
}

func newOutfitAnimation(pack *accessoryPack, now time.Time) outfitAnimation {
	return outfitAnimation{
		pack:         pack,
		selection:    Outfit{NoAccessory, NoAccessory, NoAccessory},
		automatic:    Outfit{NoAccessory, NoAccessory, NoAccessory},
		nextHeadwear: now.Add(randomInterval(4500, 6500)),
		nextEyewear:  now.Add(randomInterval(7400, 10500)),
		nextFacewear: now.Add(randomInterval(11000, 15000)),
		nextMusic:    now.Add(randomInterval(15000, 21000)),
	}
}

func (m *Model) SetOutfit(outfit Outfit) {
	if p := m.outfit.pack; p != nil {
		m.outfit.selection = p.normalize(outfit)
	}
}

func (m *Model) Listening(now time.Time) bool {
	return m.outfit.listening(now)
}

func (m *Model) ToggleMusic(now time.Time) {
	if m.outfit.pack == nil {
		return
	}
	if m.outfit.listening(now) {
		m.outfit.endMusic(now)
	} else {
		m.activity(now)
		m.outfit.startMusic(now)
	}
}

func (a *outfitAnimation) listening(now time.Time) bool {
	return a.pack != nil && now.Before(a.musicEnd)
}

func (a *outfitAnimation) startMusic(now time.Time) {
	a.musicStart = now
	a.musicEnd = now.Add(randomInterval(8500, 12500))
}

func (a *outfitAnimation) endMusic(now time.Time) {
	a.musicEnd = time.Time{}
	a.nextMusic = now.Add(randomInterval(27000, 40000))
	// Keep the previous automatic hat visible for a while after returning to it.
	a.nextHeadwear = now.Add(randomInterval(7500, 11000))
}

func (a *outfitAnimation) frame(now time.Time, mood Mood) (outfit Outfit, listening bool, musicTime float64) {
	if a.pack == nil {
		return Outfit{}, false, 0
	}
	tired := mood == Sleeping || mood == Yawn
	if !a.musicEnd.IsZero() && (tired || !now.Before(a.musicEnd)) {
		a.endMusic(now)
	}
	if !tired && mood != Stretching && mood != Daydreaming && a.musicEnd.IsZero() && !now.Before(a.nextMusic) {
		a.startMusic(now)
	}
	listening = a.listening(now)
	if mood == Idle {
		if !listening && a.selection.Headwear == AutoAccessory && !now.Before(a.nextHeadwear) {
			a.automatic.Headwear = nextAccessory(a.pack.autoHeadwear, a.automatic.Headwear)
			a.nextHeadwear = now.Add(randomInterval(7500, 12500))
		}
		if a.selection.Facewear == AutoAccessory && !now.Before(a.nextFacewear) {
			a.automatic.Facewear = nextAccessory(a.pack.autoFacewear, a.automatic.Facewear)
			a.nextFacewear = now.Add(randomInterval(14000, 21000))
		}
		if a.selection.Eyewear == AutoAccessory && !now.Before(a.nextEyewear) {
			a.automatic.Eyewear = nextAccessory(a.pack.autoEyewear, a.automatic.Eyewear)
			a.nextEyewear = now.Add(randomInterval(11000, 16500))
		}
	}

	outfit = a.resolve(a.selection, listening)
	if listening {
		musicTime = now.Sub(a.musicStart).Seconds()
	}
	return outfit, listening, musicTime
}

func nextAccessory(options []string, current string) string {
	for i, id := range options {
		if id == current {
			return options[(i+1)%len(options)]
		}
	}
	return NoAccessory
}

// ResolveOutfit previews automatic choices without advancing the animation or changing the saved slots.
func (m *Model) ResolveOutfit(selection Outfit, now time.Time) Outfit {
	return m.outfit.resolve(selection, m.Listening(now))
}

func (a *outfitAnimation) resolve(outfit Outfit, listening bool) Outfit {
	if outfit.Headwear == AutoAccessory {
		outfit.Headwear = a.automatic.Headwear
		if listening {
			outfit.Headwear = a.pack.MusicHeadwear
		}
	}
	if outfit.Facewear == AutoAccessory {
		outfit.Facewear = a.automatic.Facewear
	}
	if outfit.Eyewear == AutoAccessory {
		outfit.Eyewear = a.automatic.Eyewear
	}
	return outfit
}
