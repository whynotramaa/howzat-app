package app

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"
)

const speechTimeout = 2 * time.Minute

type Heard struct {
	Text   string `json:"text"`
	Silent bool   `json:"silent"`
}

type Speech interface {
	Transcribe(ctx context.Context, clip []byte) (Heard, error)
	Say(ctx context.Context, text string) ([]byte, error)
}

type SpeechClient struct {
	base   *url.URL
	client *http.Client
}

func NewSpeechClient(base *url.URL) *SpeechClient {
	return &SpeechClient{base: base, client: &http.Client{Timeout: speechTimeout}}
}

func (s *SpeechClient) Transcribe(ctx context.Context, clip []byte) (out Heard, err error) {
	body, err := s.ask(ctx, "transcribe", clip)
	if err != nil {
		return out, err
	}
	return out, json.Unmarshal(body, &out)
}

func (s *SpeechClient) Say(ctx context.Context, text string) ([]byte, error) {
	return s.ask(ctx, "say", []byte(text))
}

func (s *SpeechClient) ask(ctx context.Context, what string, body []byte) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.base.JoinPath(what).String(), bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	res, err := s.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer func() { _ = res.Body.Close() }()
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("speech service answered %d", res.StatusCode)
	}
	return io.ReadAll(res.Body)
}
