package generator

import (
	"testing"
	"time"
)

func TestNewPlayer_ValidConfig(t *testing.T) {
	config := Config{
		NoiseType:  "white",
		SampleRate: 44100,
		Volume:     0.5,
		FadeDur:    2 * time.Second,
	}

	player, err := NewPlayer(config)
	if err != nil {
		t.Fatalf("NewPlayer failed: %v", err)
	}
	defer player.Close()

	if player.config.NoiseType != "white" {
		t.Errorf("Expected noise type 'white', got '%s'", player.config.NoiseType)
	}
	if player.generator == nil {
		t.Error("Generator not initialized")
	}
}

func TestNewPlayer_DifferentNoiseTypes(t *testing.T) {
	noiseTypes := []string{"white", "pink", "brown"}

	for _, nt := range noiseTypes {
		t.Run(nt, func(t *testing.T) {
			config := Config{
				NoiseType:  nt,
				SampleRate: 44100,
				Volume:     0.5,
				FadeDur:    0,
			}

			player, err := NewPlayer(config)
			if err != nil {
				t.Fatalf("NewPlayer failed for %s: %v", nt, err)
			}
			defer player.Close()
		})
	}
}

func TestPlayer_Stop(t *testing.T) {
	config := Config{
		NoiseType:  "white",
		SampleRate: 44100,
		Volume:     0.5,
		FadeDur:    0,
	}

	player, err := NewPlayer(config)
	if err != nil {
		t.Fatalf("NewPlayer failed: %v", err)
	}
	defer player.Close()

	if player.stopping {
		t.Error("Player should not be stopping initially")
	}

	player.Stop()

	if !player.stopping {
		t.Error("Player should be stopping after Stop()")
	}
}

func TestPlayer_PlayShortDuration(t *testing.T) {
	config := Config{
		NoiseType:  "white",
		SampleRate: 44100,
		Volume:     0.3,
		FadeDur:    0,
	}

	player, err := NewPlayer(config)
	if err != nil {
		t.Fatalf("NewPlayer failed: %v", err)
	}
	defer player.Close()

	done := make(chan error, 1)
	go func() {
		done <- player.Play(100 * time.Millisecond)
	}()

	select {
	case err := <-done:
		if err != nil {
			t.Errorf("Play failed: %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Error("Play did not complete in time")
	}
}

func TestPlayer_Close(t *testing.T) {
	config := Config{
		NoiseType:  "white",
		SampleRate: 44100,
		Volume:     0.5,
		FadeDur:    0,
	}

	player, err := NewPlayer(config)
	if err != nil {
		t.Fatalf("NewPlayer failed: %v", err)
	}

	player.Close()

	if player.context != nil {
		t.Error("Context should be nil after Close()")
	}
}
