package pet

import (
	"math/rand/v2"
	"time"
)

type idleBreak struct {
	mood          Mood
	next, started time.Time
	duration      time.Duration
}

func (a *idleBreak) frame(character Character, now time.Time, mood Mood, progress float64, busy bool) (Mood, float64) {
	if a.next.IsZero() {
		return mood, progress
	}
	if !a.started.IsZero() {
		elapsed := now.Sub(a.started)
		if mood == Idle && !busy && elapsed < a.duration {
			return a.mood, float64(elapsed) / float64(a.duration)
		}
		a.started = time.Time{}
		a.next = now.Add(randomInterval(19000, 27500))
	}
	if mood != Idle || busy || now.Before(a.next) {
		return mood, progress
	}
	a.started, a.mood = now, Daydreaming
	a.duration = 2 * time.Second
	stretchChance := 1
	if character == Hachiware {
		stretchChance = 3
	}
	if rand.IntN(4) < stretchChance {
		a.mood, a.duration = Stretching, 1450*time.Millisecond
	}
	return a.mood, 0
}
