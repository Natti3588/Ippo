package postimage

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"image/draw"
	"image/jpeg"
	_ "image/png"
	"mime"
	"net/http"

	"github.com/disintegration/imaging"
)

const (
	MaxInputBytes  = 10 << 20
	maxInputSide   = 8192
	maxInputPixels = 16_000_000
	maxOutputSide  = 1600
	maxOutputBytes = 5 << 20
	jpegQuality    = 85
)

var (
	ErrInvalidImage    = errors.New("invalid image")
	ErrTooLarge        = errors.New("image exceeds size limit")
	ErrUnsupportedType = errors.New("unsupported or mismatched image type")
)

func ToJPEG(data []byte, contentType string) ([]byte, error) {
	if len(data) == 0 {
		return nil, ErrInvalidImage
	}
	if len(data) > MaxInputBytes {
		return nil, ErrTooLarge
	}
	mediaType, _, err := mime.ParseMediaType(contentType)
	if err != nil || (mediaType != "image/jpeg" && mediaType != "image/png") ||
		http.DetectContentType(data) != mediaType {
		return nil, ErrUnsupportedType
	}

	cfg, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil || cfg.Width <= 0 || cfg.Height <= 0 {
		return nil, ErrInvalidImage
	}
	if cfg.Width > maxInputSide || cfg.Height > maxInputSide ||
		int64(cfg.Width)*int64(cfg.Height) > maxInputPixels {
		return nil, ErrTooLarge
	}

	src, err := imaging.Decode(bytes.NewReader(data), imaging.AutoOrientation(mediaType == "image/jpeg"))
	if err != nil {
		return nil, ErrInvalidImage
	}
	if src.Bounds().Dx() > maxOutputSide || src.Bounds().Dy() > maxOutputSide {
		src = imaging.Fit(src, maxOutputSide, maxOutputSide, imaging.Linear)
	}
	if mediaType == "image/png" {
		dst := image.NewRGBA(src.Bounds())
		draw.Draw(dst, dst.Bounds(), image.White, image.Point{}, draw.Src)
		draw.Draw(dst, dst.Bounds(), src, src.Bounds().Min, draw.Over)
		src = dst
	}

	var out bytes.Buffer
	if err := jpeg.Encode(&out, src, &jpeg.Options{Quality: jpegQuality}); err != nil {
		return nil, fmt.Errorf("encode JPEG: %w", err)
	}
	if out.Len() > maxOutputBytes {
		return nil, ErrTooLarge
	}
	return out.Bytes(), nil
}
