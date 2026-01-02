package main

import (
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/fatih/color"
	"github.com/spf13/cobra"
	"github.com/user/noise-gen/generator"
)

var (
	duration   int
	volume     int
	fadeDur    int
	sampleRate int
)

var rootCmd = &cobra.Command{
	Use:   "noise-gen",
	Short: "Generate ambient background noise for focus",
	Long:  "Generate white, pink, or brown noise in your terminal for concentration and relaxation.",
}

func createNoiseCmd(noiseType string) *cobra.Command {
	return &cobra.Command{
		Use:   noiseType,
		Short: fmt.Sprintf("Generate %s noise", noiseType),
		Run: func(cmd *cobra.Command, args []string) {
			runNoise(noiseType)
		},
	}
}

func runNoise(noiseType string) {
	if volume < 0 || volume > 100 {
		color.Red("Volume must be between 0 and 100")
		os.Exit(1)
	}

	config := generator.Config{
		NoiseType:  noiseType,
		SampleRate: sampleRate,
		Volume:     float64(volume) / 100.0,
		FadeDur:    time.Duration(fadeDur) * time.Second,
	}

	player, err := generator.NewPlayer(config)
	if err != nil {
		color.Red("Failed to initialize audio: %v", err)
		os.Exit(1)
	}
	defer player.Close()

	color.Cyan("🎵 Playing %s noise (Volume: %d%%, Sample Rate: %dHz)", noiseType, volume, sampleRate)
	if duration > 0 {
		color.Green("Duration: %d minutes", duration)
	} else {
		color.Green("Duration: Infinite (Press Ctrl+C to stop)")
	}

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

	go func() {
		<-sigChan
		color.Yellow("\n🛑 Stopping playback...")
		player.Stop()
	}()

	var playDuration time.Duration
	if duration > 0 {
		playDuration = time.Duration(duration) * time.Minute
	}

	if err := player.Play(playDuration); err != nil {
		color.Red("Playback error: %v", err)
		os.Exit(1)
	}

	color.Green("\n✅ Playback completed")
}

func init() {
	whiteCmd := createNoiseCmd("white")
	pinkCmd := createNoiseCmd("pink")
	brownCmd := createNoiseCmd("brown")

	for _, cmd := range []*cobra.Command{whiteCmd, pinkCmd, brownCmd} {
		cmd.Flags().IntVarP(&duration, "duration", "d", 0, "Duration in minutes (0 for infinite)")
		cmd.Flags().IntVarP(&volume, "volume", "v", 50, "Volume level (0-100)")
		cmd.Flags().IntVarP(&fadeDur, "fade", "f", 2, "Fade in/out duration in seconds")
		cmd.Flags().IntVar(&sampleRate, "sample-rate", 44100, "Audio sample rate in Hz")
	}

	rootCmd.AddCommand(whiteCmd, pinkCmd, brownCmd)
}

func main() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}
