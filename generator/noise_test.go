package generator

import (
	"math"
	"testing"
	"time"
)

func TestWhiteNoise_Generate(t *testing.T) {
	wn := NewWhiteNoise()
	for i := 0; i < 100; i++ {
		sample := wn.Generate()
		if sample < -1.0 || sample > 1.0 {
			t.Errorf("WhiteNoise sample out of range: %f", sample)
		}
	}
}

func TestPinkNoise_Generate(t *testing.T) {
	pn := NewPinkNoise()
	for i := 0; i < 100; i++ {
		sample := pn.Generate()
		if math.IsNaN(sample) || math.IsInf(sample, 0) {
			t.Errorf("PinkNoise generated invalid sample: %f", sample)
		}
	}
}

func TestBrownNoise_Generate(t *testing.T) {
	bn := NewBrownNoise()
	for i := 0; i < 100; i++ {
		sample := bn.Generate()
		if math.IsNaN(sample) || math.IsInf(sample, 0) {
			t.Errorf("BrownNoise generated invalid sample: %f", sample)
		}
	}
}

func TestBrownNoise_Clamping(t *testing.T) {
	bn := NewBrownNoise()
	for i := 0; i < 1000; i++ {
		bn.Generate()
		if bn.last > 1.0 || bn.last < -1.0 {
			t.Errorf("BrownNoise internal state not clamped: %f", bn.last)
		}
	}
}

func TestCreateGenerator(t *testing.T) {
	tests := []struct {
		name      string
		noiseType string
		wantType  string
	}{
		{"white noise", "white", "*generator.WhiteNoise"},
		{"pink noise", "pink", "*generator.PinkNoise"},
		{"brown noise", "brown", "*generator.BrownNoise"},
		{"default fallback", "invalid", "*generator.WhiteNoise"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gen := CreateGenerator(tt.noiseType)
			if gen == nil {
				t.Fatal("CreateGenerator returned nil")
			}
			sample := gen.Generate()
			if math.IsNaN(sample) {
				t.Error("Generator produced NaN")
			}
		})
	}
}

func TestApplyFade(t *testing.T) {
	tests := []struct {
		name     string
		sample   float64
		elapsed  time.Duration
		total    time.Duration
		fadeDur  time.Duration
		wantZero bool
	}{
		{"no fade", 1.0, 5 * time.Second, 10 * time.Second, 0, false},
		{"fade in start", 1.0, 0, 10 * time.Second, 2 * time.Second, true},
		{"fade in middle", 1.0, 1 * time.Second, 10 * time.Second, 2 * time.Second, false},
		{"fade out end", 1.0, 9 * time.Second, 10 * time.Second, 2 * time.Second, false},
		{"no total duration", 1.0, 5 * time.Second, 0, 2 * time.Second, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := applyFade(tt.sample, tt.elapsed, tt.total, tt.fadeDur)
			if tt.wantZero && result != 0 {
				t.Errorf("Expected zero at start, got %f", result)
			}
			if result > tt.sample {
				t.Errorf("Fade amplified signal: %f > %f", result, tt.sample)
			}
		})
	}
}

func TestFloat64ToInt16(t *testing.T) {
	tests := []struct {
		name  string
		input float64
		want  int16
	}{
		{"max value", 1.0, 32767},
		{"min value", -1.0, -32767},
		{"zero", 0.0, 0},
		{"clamp high", 2.0, 32767},
		{"clamp low", -2.0, -32767},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := float64ToInt16(tt.input)
			if got != tt.want {
				t.Errorf("float64ToInt16(%f) = %d, want %d", tt.input, got, tt.want)
			}
		})
	}
}
