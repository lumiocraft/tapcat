package cat

import (
	"image/color"
	"testing"
)

func TestPawsTapAndReturn(t *testing.T) {
	m := NewModel(1)
	m.OnKey(SideLeft)
	for i := 0; i < 3; i++ {
		m.Update(1.0 / 60)
	}
	if m.Pose().PawL < 0.3 {
		t.Fatalf("left paw should be down, got %v", m.Pose().PawL)
	}
	if m.Pose().PawR != 0 {
		t.Fatalf("right paw must stay up, got %v", m.Pose().PawR)
	}
	for i := 0; i < 60; i++ {
		m.Update(1.0 / 60)
	}
	if m.Pose().PawL != 0 {
		t.Fatalf("paw should be back up, got %v", m.Pose().PawL)
	}
}

func TestQuickTapStillVisible(t *testing.T) {
	m := NewModel(1)
	m.OnKey(SideRight)
	m.OnKeyUp(SideRight) // key released immediately
	m.Update(0.016)
	m.Update(0.016)
	if m.Pose().PawR < 0.3 {
		t.Fatalf("a quick tap must still show, got %v", m.Pose().PawR)
	}
}

func TestSleepAndWake(t *testing.T) {
	m := NewModel(1)
	for i := 0; i < 50*10; i++ {
		m.Update(0.1)
	}
	if !m.Asleep() {
		t.Fatal("cat should be asleep after long idle")
	}
	if len(m.Pose().Zs) == 0 {
		t.Fatal("sleeping cat should float some Zs")
	}
	m.OnKey(SideAuto)
	m.Update(0.016)
	if m.Pose().Mood != MoodSurprised {
		t.Fatalf("expected surprise on wake, got %v", m.Pose().Mood)
	}
	for i := 0; i < 30; i++ {
		m.Update(0.05)
	}
	if m.Asleep() {
		t.Fatal("cat should stay awake")
	}
}

func TestFastTypingMakesHappy(t *testing.T) {
	m := NewModel(1)
	for i := 0; i < 80; i++ {
		m.OnKey(SideAuto)
		m.Update(0.07)
	}
	if m.Pose().Mood != MoodHappy {
		t.Fatalf("fast typing should be happy, got %v", m.Pose().Mood)
	}
	if m.Presses != 80 {
		t.Fatalf("presses=%d", m.Presses)
	}
}

func TestAlternatesPaws(t *testing.T) {
	m := NewModel(1)
	m.OnKey(SideAuto)
	m.Update(0.03)
	l1 := m.Pose().PawL
	m.OnKey(SideAuto)
	m.Update(0.03)
	if l1 <= 0 || m.Pose().PawR <= 0 {
		t.Fatal("auto side should alternate paws")
	}
}

func TestRenderDrawsEverywhereReasonable(t *testing.T) {
	for _, s := range []float64{0.5, 1, 1.5} {
		r := NewRenderer(s)
		m := NewModel(3)
		m.OnKey(SideLeft)
		m.Update(0.05)
		img := r.Render(m.Pose())
		if img.Bounds().Dx() != r.W || img.Bounds().Dy() != r.H {
			t.Fatal("size mismatch")
		}
		opaque := 0
		for i := 3; i < len(img.Pix); i += 4 {
			if img.Pix[i] > 0 {
				opaque++
			}
		}
		frac := float64(opaque) / float64(r.W*r.H)
		if frac < 0.3 || frac > 0.95 {
			t.Fatalf("scale %v: odd coverage %.2f", s, frac)
		}
		// corners must be transparent (clean overlay edge)
		if img.Pix[3] != 0 {
			t.Fatal("top-left corner should be transparent")
		}
	}
}

func BenchmarkRender(b *testing.B) {
	r := NewRenderer(1)
	m := NewModel(1)
	m.OnKey(SideLeft)
	m.Update(0.03)
	p := m.Pose()
	for i := 0; i < b.N; i++ {
		r.Render(p)
	}
}

func TestDemoFrames(t *testing.T) {
	f := DemoFrames(0.5, color.RGBA{255, 255, 255, 255})
	if len(f) < 100 {
		t.Fatalf("too few demo frames: %d", len(f))
	}
}
