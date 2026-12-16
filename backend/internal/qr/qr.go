package qr

import (
	"encoding/base64"
	"fmt"
	"image/color"
	"strconv"
	"strings"

	qrcode "github.com/skip2/go-qrcode"
)

const (
	DefaultSize = 280
	MinSize     = 128
	MaxSize     = 1024
)

// Options configures QR code rendering.
type Options struct {
	Size int
	FG   string
	BG   string
}

// GeneratePNG creates a PNG-encoded QR code with optional custom colors.
func GeneratePNG(content string, opts Options) ([]byte, int, error) {
	content = strings.TrimSpace(content)
	if content == "" {
		return nil, 0, fmt.Errorf("qr content cannot be empty")
	}
	if len(content) > 2048 {
		return nil, 0, fmt.Errorf("qr content exceeds maximum length of 2048 characters")
	}

	size := opts.Size
	if size <= 0 {
		size = DefaultSize
	}
	if size < MinSize {
		size = MinSize
	}
	if size > MaxSize {
		size = MaxSize
	}

	code, err := qrcode.New(content, qrcode.Medium)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to encode qr: %w", err)
	}

	if opts.FG != "" {
		if fg, err := parseHexColor(opts.FG); err == nil {
			code.ForegroundColor = fg
		}
	}
	if opts.BG != "" {
		if bg, err := parseHexColor(opts.BG); err == nil {
			code.BackgroundColor = bg
		}
	}

	pngBytes, err := code.PNG(size)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to render qr png: %w", err)
	}
	return pngBytes, size, nil
}

// EncodeDataURL converts PNG bytes to a browser-ready data URI.
func EncodeDataURL(pngBytes []byte) string {
	return "data:image/png;base64," + base64.StdEncoding.EncodeToString(pngBytes)
}

func parseHexColor(hex string) (color.RGBA, error) {
	s := strings.TrimPrefix(strings.TrimSpace(hex), "#")
	if len(s) == 3 {
		s = string([]byte{s[0], s[0], s[1], s[1], s[2], s[2]})
	}
	if len(s) != 6 {
		return color.RGBA{}, fmt.Errorf("invalid hex color %q", hex)
	}
	r, err := strconv.ParseUint(s[0:2], 16, 8)
	if err != nil {
		return color.RGBA{}, err
	}
	g, err := strconv.ParseUint(s[2:4], 16, 8)
	if err != nil {
		return color.RGBA{}, err
	}
	b, err := strconv.ParseUint(s[4:6], 16, 8)
	if err != nil {
		return color.RGBA{}, err
	}
	return color.RGBA{R: uint8(r), G: uint8(g), B: uint8(b), A: 255}, nil
}
