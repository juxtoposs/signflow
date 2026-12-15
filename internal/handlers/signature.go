package handlers

import (
	"bytes"
	"encoding/base64"
	"image/png"
	"strings"
)

// validSignature accepts an empty value or a small PNG data URL.
func validSignature(value string) bool {
	if value == "" {
		return true
	}
	data, found := strings.CutPrefix(value, "data:image/png;base64,")
	if !found || len(data) > 200_000 {
		return false
	}
	raw, err := base64.StdEncoding.DecodeString(data)
	if err != nil {
		return false
	}
	config, err := png.DecodeConfig(bytes.NewReader(raw))
	return err == nil && config.Width <= 600 && config.Height <= 200
}
