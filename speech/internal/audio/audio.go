package audio

import (
	"context"
	"encoding/binary"
	"fmt"
	"math"
	"os"
	"os/exec"
	"strings"
)

const (
	header       = 44
	frame        = 480
	voicedFrames = 10
	floor        = 0.006
	aboveNoise   = 2.5
	longest      = "31"
)

func Convert(ctx context.Context, from, to string) error {
	out, err := exec.CommandContext(ctx, "ffmpeg", "-nostdin", "-v", "error", "-y", "-protocol_whitelist", "file", "-i", from,
		"-map", "0:a:0", "-t", longest, "-ac", "1", "-ar", "16000", "-c:a", "pcm_s16le", "-map_metadata", "-1", "-fflags", "+bitexact", "-f", "wav", to).CombinedOutput()
	if err != nil {
		return fmt.Errorf("ffmpeg: %w: %s", err, strings.TrimSpace(string(out)))
	}
	return nil
}

func Silent(wavPath string) (bool, error) {
	b, err := os.ReadFile(wavPath)
	if err != nil {
		return false, err
	}
	if len(b) <= header {
		return true, nil
	}
	levels := loudness(b[header:])
	quietest := math.MaxFloat64
	for _, l := range levels {
		quietest = min(quietest, l)
	}
	needed := max(floor, min(quietest*aboveNoise, floor*aboveNoise))
	voiced := 0
	for _, l := range levels {
		if l >= needed {
			voiced++
		}
	}
	return voiced < voicedFrames, nil
}

func loudness(pcm []byte) []float64 {
	var out []float64
	for size := frame * 2; len(pcm) >= size; pcm = pcm[size:] {
		sum := 0.0
		for i := 0; i < size; i += 2 {
			v := float64(int16(binary.LittleEndian.Uint16(pcm[i:]))) / math.MaxInt16
			sum += v * v
		}
		out = append(out, math.Sqrt(sum/frame))
	}
	return out
}
