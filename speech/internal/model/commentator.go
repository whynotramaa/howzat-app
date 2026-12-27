package model

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"

	"github.com/k2-fsa/sherpa-onnx-go/sherpa_onnx"
)

const (
	michael = 16
	pace    = 1.05
)

var spoken = []string{"model.onnx", "voices.bin", "tokens.txt", "lexicon-us-en.txt"}

var errSpeak = errors.New("the model couldn't say this line")

type Commentator struct {
	tts *sherpa_onnx.OfflineTts
}

func OpenCommentator(dir string, threads int) (*Commentator, error) {
	if err := verify(dir, spoken); err != nil {
		return nil, err
	}
	at := func(name string) string { return filepath.Join(dir, name) }
	var c sherpa_onnx.OfflineTtsConfig
	c.Model.Kokoro = sherpa_onnx.OfflineTtsKokoroModelConfig{
		Model: at(spoken[0]), Voices: at(spoken[1]), Tokens: at(spoken[2]), Lexicon: at(spoken[3]),
		DataDir: at("espeak-ng-data"), Lang: "en-us", LengthScale: 1,
	}
	c.Model.NumThreads = threads
	c.Model.Provider = "cpu"
	tts := sherpa_onnx.NewOfflineTts(&c)
	if tts == nil {
		return nil, fmt.Errorf("model in %s couldn't be loaded", dir)
	}
	return &Commentator{tts}, nil
}

func (s *Commentator) Close() { sherpa_onnx.DeleteOfflineTts(s.tts) }

func (s *Commentator) Say(ctx context.Context, text string) ([]float32, int, error) {
	if err := ctx.Err(); err != nil {
		return nil, 0, err
	}
	out := s.tts.Generate(text, michael, pace)
	if out == nil || len(out.Samples) == 0 {
		return nil, 0, errSpeak
	}
	return out.Samples, out.SampleRate, nil
}
