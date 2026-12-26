package app

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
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
}

type SpeechClient struct {
	base   *url.URL
	client *http.Client
}

func NewSpeechClient(base *url.URL) *SpeechClient {
	return &SpeechClient{base: base, client: &http.Client{Timeout: speechTimeout}}
}

func (s *SpeechClient) Transcribe(ctx context.Context, clip []byte) (out Heard, err error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.base.JoinPath("transcribe").String(), bytes.NewReader(clip))
	if err != nil {
		return out, err
	}
	res, err := s.client.Do(req)
	if err != nil {
		return out, err
	}
	defer func() { _ = res.Body.Close() }()
	if res.StatusCode != http.StatusOK {
		return out, fmt.Errorf("speech service answered %d", res.StatusCode)
	}
	return out, json.NewDecoder(res.Body).Decode(&out)
}
