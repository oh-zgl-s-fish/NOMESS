package prefs

import (
	"bytes"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"path/filepath"
	"strings"

	_ "golang.org/x/image/webp"
)

func inspectImage(data []byte, maxBytes int64) (ext string, err error) {
	if len(data) == 0 {
		return "", invalidf("image_empty", "", "image is empty")
	}
	if int64(len(data)) > maxBytes {
		return "", invalidf("image_too_large", "", "image is %d bytes, limit is %d bytes", len(data), maxBytes)
	}
	format := ""
	switch {
	case len(data) >= 3 && data[0] == 0xff && data[1] == 0xd8 && data[2] == 0xff:
		format = "jpeg"
	case len(data) >= 8 && bytes.Equal(data[:8], []byte{0x89, 'P', 'N', 'G', 0x0d, 0x0a, 0x1a, 0x0a}):
		format = "png"
	case len(data) >= 12 && string(data[:4]) == "RIFF" && string(data[8:12]) == "WEBP":
		format = "webp"
	default:
		return "", invalidf("image_type", "", "only JPEG, PNG, and WebP images are accepted")
	}
	cfg, decoded, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return "", invalidf("image_magic", "", "image could not be decoded: %v", err)
	}
	if decoded != format {
		return "", invalidf("image_magic", "", "image magic/format mismatch: %s vs %s", format, decoded)
	}
	if cfg.Width <= 0 || cfg.Height <= 0 || cfg.Width > 12000 || cfg.Height > 12000 || int64(cfg.Width)*int64(cfg.Height) > 36_000_000 {
		return "", invalidf("image_dimensions", "", "image dimensions are not supported")
	}
	switch format {
	case "jpeg":
		return ".jpg", nil
	case "png":
		return ".png", nil
	default:
		return ".webp", nil
	}
}

func contentTypeForExt(ext string) string {
	switch strings.ToLower(filepath.Ext(ext)) {
	case ".jpg", ".jpeg":
		return "image/jpeg"
	case ".png":
		return "image/png"
	case ".webp":
		return "image/webp"
	default:
		return "application/octet-stream"
	}
}

func AssetContentType(path string) string { return contentTypeForExt(path) }
