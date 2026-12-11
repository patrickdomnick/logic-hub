package core

import (
	"math"
	"testing"
)

func TestComputeSolarStateBounds(t *testing.T) {
	for h := -2; h <= 26; h++ {
		s := ComputeSolarState(float32(h))
		n := math.Sqrt(float64(s.DirX*s.DirX + s.DirY*s.DirY + s.DirZ*s.DirZ))
		if math.Abs(n-1.0) > 1e-4 {
			t.Fatalf("hour %d: sun dir not normalized (%f)", h, n)
		}
		if s.Intensity < 0 || s.Intensity > 1.01 {
			t.Fatalf("hour %d: intensity out of bounds (%f)", h, s.Intensity)
		}
		if s.Warmth < 0 || s.Warmth > 1.01 {
			t.Fatalf("hour %d: warmth out of bounds (%f)", h, s.Warmth)
		}
		if s.Twilight < 0 || s.Twilight > 1.01 {
			t.Fatalf("hour %d: twilight out of bounds (%f)", h, s.Twilight)
		}
	}
}

func TestRngDeterminismAndMixing(t *testing.T) {
	a := NewRng(42)
	b := NewRng(42)
	for i := 0; i < 64; i++ {
		if a.Next() != b.Next() {
			t.Fatalf("rng mismatch at step %d", i)
		}
	}
	z := NewRng(0)
	if z.Next() == 0 {
		t.Fatal("zero seed produced zero output")
	}
	s0 := MixSeed(0x42524944, 0)
	s1 := MixSeed(0x42524944, 1)
	if s0 == 0 || s1 == 0 || s0 == s1 {
		t.Fatalf("bad mixed seeds: %d, %d", s0, s1)
	}
	d1 := DailySeed(0x42524944, 20261210)
	d2 := DailySeed(0x42524944, 20261211)
	if d1 == 0 || d2 == 0 || d1 == d2 {
		t.Fatalf("bad daily seeds: %d, %d", d1, d2)
	}
}
