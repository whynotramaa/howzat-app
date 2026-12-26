package httpapi

import (
	"github.com/whynotramaa/howzat-app/server/internal/pdf"
	"github.com/whynotramaa/howzat-app/server/internal/web"
)

const longestCode = 300

type CodeInput struct {
	Text string `json:"text"`
}

func drawCode(c *web.Context) (any, error) {
	var in CodeInput
	if err := c.Body(&in); err != nil {
		return nil, err
	}
	if in.Text == "" || len(in.Text) > longestCode {
		return nil, web.Invalid("bad_code", "This code couldn't be drawn.")
	}
	svg, err := pdf.SVG(in.Text)
	return web.File{Type: "image/svg+xml", Body: svg}, err
}
