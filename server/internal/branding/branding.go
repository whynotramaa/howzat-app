package branding

import (
	"bytes"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"math"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/whynotramaa/howzat-app/server/internal/pdf"
	"github.com/whynotramaa/howzat-app/server/internal/store/db"
	"github.com/whynotramaa/howzat-app/server/internal/web"
)

const (
	maxLogoSide = 4096
	minContrast = 4.5
)

func Of(dataDir string, a db.Academy) (pdf.Brand, error) {
	brand := pdf.Brand{Name: a.Name, Place: a.City, Accent: a.Accent, LogoType: a.LogoType}
	if a.LogoType == "" {
		return brand, nil
	}
	var err error
	brand.Logo, err = Logo(dataDir, a)
	return brand, err
}

func Logo(dataDir string, a db.Academy) ([]byte, error) {
	return os.ReadFile(filepath.Join(dataDir, "logos", a.ID))
}

func PutLogo(dataDir, academy string, body []byte) (kind string, err error) {
	kind = http.DetectContentType(body)
	size, _, err := image.DecodeConfig(bytes.NewReader(body))
	if err != nil || (kind != "image/png" && kind != "image/jpeg") || size.Width > maxLogoSide || size.Height > maxLogoSide {
		return "", web.Invalid("bad_image", "Use a PNG or JPEG logo.")
	}
	folder := filepath.Join(dataDir, "logos")
	if err := os.MkdirAll(folder, 0o750); err != nil {
		return "", err
	}
	return kind, os.WriteFile(filepath.Join(folder, academy), body, 0o600)
}

func ReadableAccent(hex string) (string, error) {
	if hex == "" {
		return "", nil
	}
	n, err := strconv.ParseUint(strings.TrimPrefix(hex, "#"), 16, 32)
	if err != nil || len(hex) != 7 {
		return "", web.Invalid("bad_accent", "Choose a colour.")
	}
	rgb := [3]float64{float64(n >> 16), float64(n >> 8 & 255), float64(n & 255)}
	for contrastWithWhite(rgb) < minContrast {
		for i := range rgb {
			rgb[i] *= 0.95
		}
	}
	return "#" + hexByte(rgb[0]) + hexByte(rgb[1]) + hexByte(rgb[2]), nil
}

func hexByte(v float64) string {
	s := strconv.FormatInt(int64(v), 16)
	if len(s) == 1 {
		return "0" + s
	}
	return s
}

func contrastWithWhite(rgb [3]float64) float64 {
	linear := func(v float64) float64 {
		v = math.Floor(v) / 255
		if v <= 0.04045 {
			return v / 12.92
		}
		return math.Pow((v+0.055)/1.055, 2.4)
	}
	return 1.05 / (0.2126*linear(rgb[0]) + 0.7152*linear(rgb[1]) + 0.0722*linear(rgb[2]) + 0.05)
}
