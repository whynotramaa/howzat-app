package api

type AppInfo struct {
	Name   string  `json:"name"`
	Sports []Sport `json:"sports"`
}

type Sport struct {
	ID      string `json:"id"`
	Enabled bool   `json:"enabled"`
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
