package generator

import (
	"math"
	"math/rand"
	"time"
)

type NoiseGenerator interface {
	Generate() float64
}

type WhiteNoise struct {
	rng *rand.Rand
}

func NewWhiteNoise() *WhiteNoise {
	return &WhiteNoise{
		rng: rand.New(rand.NewSource(time.Now().UnixNano())),
	}
}

func (w *WhiteNoise) Generate() float64 {
	return w.rng.Float64()*2.0 - 1.0
}

type PinkNoise struct {
	rng    *rand.Rand
	b0, b1, b2, b3, b4, b5, b6 float64
}

func NewPinkNoise() *PinkNoise {
	return &PinkNoise{
		rng: rand.New(rand.NewSource(time.Now().UnixNano())),
	}
}

func (p *PinkNoise) Generate() float64 {
	white := p.rng.Float64()*2.0 - 1.0
	p.b0 = 0.99886*p.b0 + white*0.0555179
	p.b1 = 0.99332*p.b1 + white*0.0750759
	p.b2 = 0.96900*p.b2 + white*0.1538520
	p.b3 = 0.86650*p.b3 + white*0.3104856
	p.b4 = 0.55000*p.b4 + white*0.5329522
	p.b5 = -0.7616*p.b5 - white*0.0168980
	pink := p.b0 + p.b1 + p.b2 + p.b3 + p.b4 + p.b5 + p.b6 + white*0.5362
	p.b6 = white * 0.115926
	return pink * 0.11
}

type BrownNoise struct {
	rng  *rand.Rand
	last float64
}

func NewBrownNoise() *BrownNoise {
	return &BrownNoise{
		rng:  rand.New(rand.NewSource(time.Now().UnixNano())),
		last: 0.0,
	}
}

func (b *BrownNoise) Generate() float64 {
	white := b.rng.Float64()*2.0 - 1.0
	b.last = (b.last + white*0.02) * 0.998
	if b.last > 1.0 {
		b.last = 1.0
	} else if b.last < -1.0 {
		b.last = -1.0
	}
	return b.last * 3.5
}

func CreateGenerator(noiseType string) NoiseGenerator {
	switch noiseType {
	case "white":
		return NewWhiteNoise()
	case "pink":
		return NewPinkNoise()
	case "brown":
		return NewBrownNoise()
	default:
		return NewWhiteNoise()
	}
}

func applyFade(sample float64, elapsed, total time.Duration, fadeDur time.Duration) float64 {
	if fadeDur == 0 {
		return sample
	}

	if elapsed < fadeDur {
		fadeIn := float64(elapsed) / float64(fadeDur)
		return sample * fadeIn
	}

	if total > 0 && elapsed > total-fadeDur {
		fadeOut := float64(total-elapsed) / float64(fadeDur)
		return sample * fadeOut
	}

	return sample
}

func float64ToInt16(f float64) int16 {
	if f > 1.0 {
		f = 1.0
	} else if f < -1.0 {
		f = -1.0
	}
	return int16(f * math.MaxInt16)
}
