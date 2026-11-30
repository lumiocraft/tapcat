package cat

import (
	"math"
	"math/rand"
)

// Side tells which paw a key press belongs to.
type Side int

const (
	SideAuto  Side = iota // alternate paws
	SideLeft              // left hand of the keyboard
	SideRight             // right hand of the keyboard
	SideBoth              // space bar: both paws
)

const (
	sleepAfter  = 45.0 // seconds without typing before the cat falls asleep
	drowsyAfter = 20.0
	minDown     = 0.055 // a paw stays down at least this long so quick taps are visible
)

// Model is the animation state machine. It is not safe for concurrent use;
// the overlay drives it from a single thread.
type Model struct {
	rng *rand.Rand

	pose Pose

	pawLTarget, pawRTarget float64
	pawLHold, pawRHold     float64
	nextSide               Side

	t           float64
	idle        float64
	rate        float64 // presses per second (smoothed)
	sinceKey    float64
	combo       int
	surprise    float64
	blinkIn     float64
	blinkT      float64
	zIn         float64
	happy       bool
	petT        float64
	lastFrameAt float64

	// Presses counts every key press seen (the key identity is never stored).
	Presses uint64
}

// NewModel returns a model. seed makes the random blinks/keys deterministic.
func NewModel(seed int64) *Model {
	m := &Model{rng: rand.New(rand.NewSource(seed)), nextSide: SideLeft}
	m.pose.KeyL, m.pose.KeyR = -1, -1
	m.blinkIn = 2 + m.rng.Float64()*3
	m.blinkT = -1
	return m
}

// Pose returns the current pose (valid until the next call to Update/OnKey).
func (m *Model) Pose() Pose { return m.pose }

// Asleep reports whether the cat is sleeping.
func (m *Model) Asleep() bool { return m.pose.Mood == MoodAsleep }

// Busy reports whether something is animating fast enough to want ~30 fps.
func (m *Model) Busy() bool {
	p := m.pose
	return p.PawL > 0.02 || p.PawR > 0.02 || m.pawLTarget > 0 || m.pawRTarget > 0 ||
		p.Bob > 0.02 || math.Abs(p.Lean) > 0.02 || len(p.Hearts) > 0 || p.KeyLGlow > 0.03 || p.KeyRGlow > 0.03 ||
		m.surprise > 0 || m.petT > 0 || m.blinkT >= 0
}

// IntervalMS suggests how long to wait until the next frame.
func (m *Model) IntervalMS() int {
	switch {
	case m.Busy():
		return 16
	case m.Asleep():
		return 150
	default:
		return 66
	}
}

// OnKey is called for every key-down event.
func (m *Model) OnKey(side Side) {
	m.Presses++
	wasAsleep := m.pose.Mood == MoodAsleep
	if wasAsleep || m.idle > drowsyAfter {
		m.surprise = 0.35
		m.pose.Zs = m.pose.Zs[:0]
	}
	m.idle = 0
	if m.sinceKey < 1.5 {
		m.combo++
	} else {
		m.combo = 1
	}
	m.sinceKey = 0
	// Smoothed press rate: a quick EMA over inter-press gaps.
	m.rate += 1.0

	if side == SideAuto {
		side = m.nextSide
	}
	switch side {
	case SideLeft:
		m.pressL()
		m.nextSide = SideRight
	case SideRight:
		m.pressR()
		m.nextSide = SideLeft
	case SideBoth:
		m.pressL()
		m.pressR()
	}
	m.pose.Bob = 1
	switch side {
	case SideLeft:
		m.pose.Lean = -1
	case SideRight:
		m.pose.Lean = 1
	default:
		m.pose.Lean = 0
	}

	if m.combo > 0 && m.combo%30 == 0 {
		m.spawnHeart()
	}
}

func (m *Model) pressL() {
	m.pawLTarget, m.pawLHold = 1, minDown
	m.pose.KeyL = m.rng.Intn(kbRows)*kbCols + 1 + m.rng.Intn(4)
	m.pose.KeyLGlow = 1
}

func (m *Model) pressR() {
	m.pawRTarget, m.pawRHold = 1, minDown
	m.pose.KeyR = m.rng.Intn(kbRows)*kbCols + 5 + m.rng.Intn(4)
	m.pose.KeyRGlow = 1
}

func (m *Model) spawnHeart() {
	if len(m.pose.Hearts) > 6 {
		return
	}
	m.pose.Hearts = append(m.pose.Hearts, Floaty{X: 70 + m.rng.Float64()*80, Y: 40, Life: 1.6, Scale: 0.9 + m.rng.Float64()*0.6})
}

// OnKeyUp is a hook for key releases (paws lift by themselves).
func (m *Model) OnKeyUp(side Side) {
	// Paws already lift on their own after a short minimum press time, so a
	// released key needs no extra handling. Kept so overlays can report it.
	_ = side
}

func approach(cur, target, k, dt float64) float64 {
	return cur + (target-cur)*(1-math.Exp(-k*dt))
}

// Update advances the animation by dt seconds.
func (m *Model) Update(dt float64) {
	if dt <= 0 {
		return
	}
	if dt > 0.25 {
		dt = 0.25
	}
	p := &m.pose
	m.t += dt
	m.idle += dt
	m.sinceKey += dt
	m.rate *= math.Exp(-dt * 1.6)

	// Paws.
	if m.pawLHold > 0 {
		m.pawLHold -= dt
	} else if m.pawLTarget > 0 {
		m.pawLTarget = 0
	}
	if m.pawRHold > 0 {
		m.pawRHold -= dt
	} else if m.pawRTarget > 0 {
		m.pawRTarget = 0
	}
	kl, kr := 16.0, 16.0
	if m.pawLTarget > 0 {
		kl = 55
	}
	if m.pawRTarget > 0 {
		kr = 55
	}
	p.PawL = approach(p.PawL, m.pawLTarget, kl, dt)
	p.PawR = approach(p.PawR, m.pawRTarget, kr, dt)
	if p.PawL < 0.005 && m.pawLTarget == 0 {
		p.PawL = 0
	}
	if p.PawR < 0.005 && m.pawRTarget == 0 {
		p.PawR = 0
	}
	p.KeyLGlow = approach(p.KeyLGlow, 0, 7, dt)
	p.KeyRGlow = approach(p.KeyRGlow, 0, 7, dt)
	p.Bob = approach(p.Bob, 0, 11, dt)
	p.Lean = approach(p.Lean, 0, 9, dt)

	// Mood.
	if m.petT > 0 {
		m.petT -= dt
	}
	if m.surprise > 0 {
		m.surprise -= dt
	}
	switch {
	case m.idle > sleepAfter:
		p.Mood = MoodAsleep
	case m.surprise > 0:
		p.Mood = MoodSurprised
	case m.petT > 0:
		p.Mood = MoodHappy
	default:
		if m.happy && m.rate < 1.5 {
			m.happy = false
		} else if !m.happy && m.rate > 2.8 {
			m.happy = true
		}
		if m.happy {
			p.Mood = MoodHappy
		} else {
			p.Mood = MoodNormal
		}
	}

	// Blinking and drowsiness.
	if m.blinkT >= 0 {
		m.blinkT += dt
		x := m.blinkT / 0.16
		if x >= 1 {
			m.blinkT = -1
			p.Blink = 0
		} else {
			p.Blink = math.Sin(math.Pi * x)
		}
	} else {
		m.blinkIn -= dt
		if m.blinkIn <= 0 {
			m.blinkT = 0
			m.blinkIn = 2.5 + m.rng.Float64()*4
		}
	}
	if m.idle > drowsyAfter && p.Mood == MoodNormal {
		p.Blink = math.Max(p.Blink, 0.5+0.35*math.Sin(m.t*0.8))
	}

	// Tail: lazy when idle, wiggly when typing.
	speed := 1.6 + math.Min(m.rate, 6)*0.9
	if p.Mood == MoodAsleep {
		speed = 0.5
	}
	p.Tail = math.Sin(m.t*speed) * (0.7 + 0.3*math.Min(m.rate/4, 1))

	// Particles.
	hs := p.Hearts[:0]
	for _, h := range p.Hearts {
		h.Age += dt
		if h.Age < h.Life {
			hs = append(hs, h)
		}
	}
	p.Hearts = hs
	if p.Mood == MoodAsleep {
		m.zIn -= dt
		if m.zIn <= 0 {
			m.zIn = 1.5
			if len(p.Zs) < 4 {
				p.Zs = append(p.Zs, Floaty{X: 150, Y: 52, Life: 2.4, Scale: 0.8 + 0.3*m.rng.Float64()})
			}
		}
	}
	zs := p.Zs[:0]
	for _, z := range p.Zs {
		z.Age += dt
		if z.Age < z.Life {
			zs = append(zs, z)
		}
	}
	p.Zs = zs
}

// Pet is called when the user clicks the cat: it wakes up and purrs.
func (m *Model) Pet() {
	m.idle = 0
	m.petT = 1.6
	m.pose.Zs = m.pose.Zs[:0]
	m.pose.Bob = 1
	m.spawnHeart()
	m.spawnHeart()
}

// Sleep sends the cat to bed right away (used when the overlay is paused).
func (m *Model) Sleep() { m.idle = sleepAfter + 1 }

// Wake keeps the frame loop at full speed for one more tick (used while the
// cat is being dragged).
func (m *Model) Wake() { m.pose.Bob = math.Max(m.pose.Bob, 0.03) }
