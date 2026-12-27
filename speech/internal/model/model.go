package model

import (
	"bufio"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/k2-fsa/sherpa-onnx-go/sherpa_onnx"
)

const (
	checksums    = "SHA256SUMS"
	hotwords     = "hotwords.txt"
	vocabulary   = "bpe.vocab"
	sampleRate   = 16000
	features     = 80
	hotwordScore = 1.5
	activePaths  = 4
)

var required = []string{"encoder.onnx", "decoder.onnx", "joiner.onnx", "tokens.txt"}

var errDecode = errors.New("the model couldn't read this clip")

type Transducer struct {
	recognizer *sherpa_onnx.OfflineRecognizer
}

func Open(dir string, threads int) (*Transducer, error) {
	if err := verify(dir, required); err != nil {
		return nil, err
	}
	at := func(name string) string { return filepath.Join(dir, name) }
	c := sherpa_onnx.OfflineRecognizerConfig{
		FeatConfig:     sherpa_onnx.FeatureConfig{SampleRate: sampleRate, FeatureDim: features},
		DecodingMethod: "greedy_search",
	}
	c.ModelConfig.Transducer = sherpa_onnx.OfflineTransducerModelConfig{Encoder: at(required[0]), Decoder: at(required[1]), Joiner: at(required[2])}
	c.ModelConfig.Tokens = at(required[3])
	c.ModelConfig.NumThreads = threads
	c.ModelConfig.Provider = "cpu"
	if exists(at(hotwords)) && exists(at(vocabulary)) {
		c.DecodingMethod, c.MaxActivePaths = "modified_beam_search", activePaths
		c.HotwordsFile, c.HotwordsScore = at(hotwords), hotwordScore
		c.ModelConfig.ModelingUnit, c.ModelConfig.BpeVocab = "bpe", at(vocabulary)
	}
	r := sherpa_onnx.NewOfflineRecognizer(&c)
	if r == nil {
		return nil, fmt.Errorf("model in %s couldn't be loaded", dir)
	}
	return &Transducer{r}, nil
}

func (t *Transducer) Close() { sherpa_onnx.DeleteOfflineRecognizer(t.recognizer) }

func (t *Transducer) Transcribe(ctx context.Context, wavPath string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	wave := sherpa_onnx.ReadWave(wavPath)
	if wave == nil {
		return "", errDecode
	}
	stream := sherpa_onnx.NewOfflineStream(t.recognizer)
	if stream == nil {
		return "", errDecode
	}
	defer sherpa_onnx.DeleteOfflineStream(stream)
	stream.AcceptWaveform(wave.SampleRate, wave.Samples)
	t.recognizer.Decode(stream)
	result := stream.GetResult()
	if result == nil {
		return "", errDecode
	}
	return strings.ToLower(strings.TrimSpace(result.Text)), nil
}

func verify(dir string, needed []string) error {
	f, err := os.Open(filepath.Join(dir, checksums))
	if err != nil {
		return err
	}
	defer func() { _ = f.Close() }()
	listed := map[string]string{}
	for lines := bufio.NewScanner(f); lines.Scan(); {
		if fields := strings.Fields(lines.Text()); len(fields) == 2 {
			listed[strings.TrimPrefix(fields[1], "*")] = fields[0]
		}
	}
	for _, name := range needed {
		if listed[name] == "" {
			return fmt.Errorf("%s isn't in %s", name, checksums)
		}
	}
	for name, want := range listed {
		got, err := sum(filepath.Join(dir, name))
		if err != nil {
			return err
		}
		if got != want {
			return fmt.Errorf("%s doesn't match %s", name, checksums)
		}
	}
	return nil
}

func sum(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer func() { _ = f.Close() }()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

func exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}
