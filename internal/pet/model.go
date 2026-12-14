package pet

import (
	"math"
	"time"
)

type Character string

const (
	Fish      Character = "blue-fish"
	Usagi     Character = "usagi"
	Hachiware Character = "hachiware"
	Chiikawa  Character = "chiikawa"
)

func (c Character) Name() string {
	switch c {
	case Usagi:
		return "乌萨奇"
	case Hachiware:
		return "小八"
	case Chiikawa:
		return "吉伊"
	}
	return "蓝色大肥鱼"
}

func DesktopCharacters() [3]Character {
	return [3]Character{Usagi, Hachiware, Chiikawa}
}

func (c Character) Selectable() bool {
	for _, character := range DesktopCharacters() {
		if c == character {
			return true
		}
	}
	return false
}

func (c Character) Next() Character {
	characters := DesktopCharacters()
	for i, character := range characters {
		if c == character {
			return characters[(i+1)%len(characters)]
		}
	}
	return characters[0]
}

type Mood uint8

const (
	Idle Mood = iota
	Following
	Typing
	Clicked
	Scrolled
	Curious
	Greeting
	Snack
	Dragged
	Yawn
	Sleeping
	Waking
	Daydreaming
	Stretching
)

type Pose struct {
	job               Assignment
	Mood              Mood
	Time, MoodElapsed float64
	Progress          float64
	Input             InputFeedback
	Outfit            Outfit
	Listening         bool
	MusicTime         float64
	face              facePose
}

type Model struct {
	Character                                                 Character
	started, updated, lastInput, lastMove, lastKey, lastHover time.Time
	reaction                                                  Mood
	reactionAt                                                time.Time
	reactionDuration                                          time.Duration
	pose                                                      Pose
	moodSince                                                 time.Time
	input                                                     inputActivity
	face                                                      faceAnimation
	outfit                                                    outfitAnimation
	idleBreak                                                 idleBreak
	dragging, paused                                          bool
}

const (
	yawnAfter  = 24 * time.Second
	sleepAfter = 27 * time.Second
)

func New(character Character, now time.Time) *Model {
	m := &Model{
		Character: character, started: now, updated: now, lastInput: now,
		moodSince: now, input: newInputActivity(character),
	}
	if load := expressionLoaders[character]; load != nil {
		if pack, _ := load(); pack != nil {
			m.face = newFaceAnimation(pack, character)
		}
	}
	if load := accessoryLoaders[character]; load != nil {
		if pack, _ := load(); pack != nil {
			m.outfit = newOutfitAnimation(pack, now)
		}
	}
	if character == Hachiware || character == Chiikawa {
		m.idleBreak.next = now.Add(randomInterval(10500, 15000))
	}
	return m
}

func (m *Model) Select(character Character, now time.Time) {
	*m = *New(character, now)
	m.React(Greeting, now)
}

func (m *Model) SetPaused(paused bool, now time.Time) {
	m.paused = paused
	m.lastInput = now
	m.ClearInput()
	if m.reaction == Clicked || m.reaction == Scrolled || m.reaction == Waking {
		m.reactionAt = time.Time{}
	}
}

func (m *Model) activity(now time.Time) bool {
	waking := !m.paused && now.Sub(m.lastInput) >= yawnAfter
	m.lastInput = now
	if waking {
		m.React(Waking, now)
		m.face.announce(surpriseSignal, now)
	}
	return waking
}

func (m *Model) DoubleClick(now time.Time) {
	m.React(Greeting, now)
	m.face.announce(surpriseSignal, now)
}

func (m *Model) ClearInput() {
	m.input = newInputActivity(m.Character)
	m.lastKey, m.lastMove = time.Time{}, time.Time{}
}

func (m *Model) Key(index int, down bool, now time.Time) {
	if m.paused || index < 0 || index >= KeyCount {
		return
	}
	key := &m.input.keys[index]
	if IsMomentaryKey(index) && down {
		key.held = false
	}
	key.change(down, now)
	if down {
		m.activity(now)
		m.lastKey = now
	}
}

func (m *Model) MouseMove(now time.Time) {
	if !m.paused {
		m.activity(now)
		m.lastMove = now
	}
}

func (m *Model) MouseDelta(dx, dy float64, now time.Time) {
	if !m.paused {
		m.MouseMove(now)
		m.input.move(dx, dy, now)
	}
}

func (m *Model) MouseButton(button MouseButton, down bool, now time.Time) {
	if m.paused || button >= mouseButtonCount {
		return
	}
	changed := m.input.buttons[button].change(down, now)
	if down && changed && !m.activity(now) {
		m.React(Clicked, now)
	}
}

func (m *Model) Scroll(amount int, now time.Time) {
	if m.paused || amount == 0 {
		return
	}
	m.input.scroll(amount, now)
	if !m.activity(now) {
		m.React(Scrolled, now)
	}
}

func (m *Model) Hover(now time.Time) {
	if now.Sub(m.lastHover) > 2400*time.Millisecond {
		m.lastHover = now
		if !m.activity(now) {
			m.React(Curious, now)
		}
	}
}

func (m *Model) Drag(active bool, now time.Time) {
	if active || m.dragging {
		m.lastInput = now
	}
	m.dragging = active
}

func reactionLength(mood Mood) time.Duration {
	switch mood {
	case Clicked:
		return 660 * time.Millisecond
	case Scrolled:
		return 840 * time.Millisecond
	case Curious:
		return 1050 * time.Millisecond
	case Greeting:
		return 1800 * time.Millisecond
	case Snack:
		return 2350 * time.Millisecond
	case Waking:
		return 1080 * time.Millisecond
	}
	return 0
}

func (m *Model) React(mood Mood, now time.Time) {
	length := reactionLength(mood)
	if length == 0 {
		return
	}
	active := now.Sub(m.reactionAt) < m.reactionDuration
	if active {
		direct := mood == Greeting || mood == Snack
		important := m.reaction == Greeting || m.reaction == Snack || m.reaction == Waking
		if (!direct && important) || (mood == m.reaction && now.Sub(m.reactionAt) < length/2) {
			return
		}
	}
	m.reaction, m.reactionAt, m.reactionDuration = mood, now, length
	if mood == Greeting || mood == Snack {
		m.lastInput = now
	}
}

func (m *Model) currentMood(now time.Time) (Mood, float64) {
	silent := now.Sub(m.lastInput)
	switch {
	case m.dragging:
		return Dragged, 0
	case now.Sub(m.reactionAt) < m.reactionDuration:
		return m.reaction, float64(now.Sub(m.reactionAt)) / float64(m.reactionDuration)
	case !m.paused && silent >= sleepAfter:
		return Sleeping, 0
	case !m.paused && silent >= yawnAfter:
		return Yawn, float64(silent-yawnAfter) / float64(sleepAfter-yawnAfter)
	case now.Sub(m.lastKey) < 820*time.Millisecond && !m.lastMove.After(m.lastKey):
		return Typing, 0
	case now.Sub(m.lastMove) < 700*time.Millisecond:
		return Following, 0
	}
	return Idle, 0
}

func (m *Model) Frame(now time.Time) Pose {
	step := clamp(now.Sub(m.updated).Seconds(), 0, .08)
	m.updated = now
	held := m.input.hasHeldInput()
	if held {
		m.lastInput = now
	}
	mood, progress := m.currentMood(now)
	mood, progress = m.idleBreak.frame(m.Character, now, mood, progress,
		held || m.paused || m.outfit.listening(now) || now.Sub(m.lastInput) < 2*time.Second)
	if mood != m.pose.Mood {
		m.moodSince = now
	}
	m.pose = Pose{
		Mood: mood, Progress: progress,
		Time: now.Sub(m.started).Seconds(), MoodElapsed: now.Sub(m.moodSince).Seconds(),
		Input: m.input.frame(now, step),
	}
	if m.face.pack != nil {
		input := m.pose.Input
		typing := input.LeftHand.Key != NoKey || input.RightHand.Key != NoKey || now.Sub(m.lastKey) < 660*time.Millisecond
		pointerMoved := now.Sub(m.lastMove) < 1050*time.Millisecond
		m.pose.face = m.face.frame(now, step, m.pose, typing, pointerMoved)
	}
	m.pose.Outfit, m.pose.Listening, m.pose.MusicTime = m.outfit.frame(now, mood)
	return m.pose
}

func clamp(v, low, high float64) float64 { return math.Max(low, math.Min(high, v)) }
func blend(a, b, weight float64) float64 { return a + (b-a)*weight }
