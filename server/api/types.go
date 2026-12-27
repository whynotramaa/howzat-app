package api

import "github.com/whynotramaa/howzat-app/engine"

type AppInfo struct {
	Name   string  `json:"name"`
	Sports []Sport `json:"sports"`
	Google bool    `json:"google"`
	Email  bool    `json:"email"`
	Voice  bool    `json:"voice"`
}

type Sport struct {
	ID      string          `json:"id"`
	Enabled bool            `json:"enabled"`
	Formats []engine.Format `json:"formats"`
}

type Readiness struct {
	Ready  bool            `json:"ready"`
	Checks map[string]bool `json:"checks"`
}

type ErrorResponse struct {
	Error ErrorBody `json:"error"`
}

type ErrorBody struct {
	Code    string         `json:"code"`
	Message string         `json:"message"`
	Details map[string]any `json:"details"`
}

type Crest struct {
	Shape   string `json:"shape"`
	Pattern string `json:"pattern"`
	Motif   string `json:"motif"`
	Text    string `json:"text"`
	A       string `json:"a"`
	B       string `json:"b"`
	C       string `json:"c"`
}
