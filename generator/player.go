package generator

import (
	"encoding/binary"
	"fmt"
	"time"

	"github.com/hajimehoshi/oto/v2"
)

type Config struct {
	NoiseType  string
	SampleRate int
	Volume     float64
	FadeDur    time.Duration
}

type Player struct {
	config    Config
	generator NoiseGenerator
	context   *oto.Context
	player    *oto.Player
	stopping  bool
}

func NewPlayer(config Config) (*Player, error) {
	op := &oto.NewContextOptions{
		SampleRate:   config.SampleRate,
		ChannelCount: 1,
		Format:       oto.FormatSignedInt16LE,
	}

	ctx, ready, err := oto.NewContext(op)
	if err != nil {
		return nil, fmt.Errorf("failed to create audio context: %w", err)
	}
	<-ready

	return &Player{
		config:    config,
		generator: CreateGenerator(config.NoiseType),
		context:   ctx,
	}, nil
}

func (p *Player) Play(duration time.Duration) error {
	p.player = p.context.NewPlayer()
	defer p.player.Close()

	bufferSize := p.config.SampleRate / 10
	buffer := make([]byte, bufferSize*2)

	startTime := time.Now()
	ticker := time.NewTicker(time.Second / 10)
	defer ticker.Stop()

	for {
		if p.stopping {
			break
		}

		elapsed := time.Since(startTime)
		if duration > 0 && elapsed >= duration {
			break
		}

		for i := 0; i < bufferSize; i++ {
			sample := p.generator.Generate()
			sample *= p.config.Volume
			sample = applyFade(sample, elapsed+time.Duration(i)*time.Second/time.Duration(p.config.SampleRate), duration, p.config.FadeDur)

			int16Sample := float64ToInt16(sample)
			binary.LittleEndian.PutUint16(buffer[i*2:], uint16(int16Sample))
		}

		if _, err := p.player.Write(buffer); err != nil {
			return fmt.Errorf("failed to write audio: %w", err)
		}

		<-ticker.C
	}

	if p.config.FadeDur > 0 {
		time.Sleep(p.config.FadeDur)
	}

	return nil
}

func (p *Player) Stop() {
	p.stopping = true
}

func (p *Player) Close() {
	if p.player != nil {
		p.player.Close()
	}
	if p.context != nil {
		if err := p.context.Suspend(); err == nil {
			p.context = nil
		}
	}
}
