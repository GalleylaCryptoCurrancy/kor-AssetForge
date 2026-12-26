package storage

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"io"
)

type ImageVariant struct {
	Name      string `json:"name"`
	Width     int    `json:"width"`
	SizeBytes int    `json:"size_bytes"`
}

var imageVariantWidths = []int{320, 640, 1280}

func ProcessImageVariants(reader io.Reader, mimeType string) ([]ImageVariant, [][]byte, error) {
	if mimeType != "image/jpeg" && mimeType != "image/png" {
		return nil, nil, fmt.Errorf("image processing is not supported for %s", mimeType)
	}

	src, _, err := image.Decode(reader)
	if err != nil {
		return nil, nil, fmt.Errorf("decode image: %w", err)
	}

	var variants []ImageVariant
	var encodedVariants [][]byte
	for _, width := range imageVariantWidths {
		if width >= src.Bounds().Dx() {
			continue
		}
		height := src.Bounds().Dy() * width / src.Bounds().Dx()
		resized := resizeNearest(src, width, height)
		var output bytes.Buffer
		if mimeType == "image/jpeg" {
			err = jpeg.Encode(&output, resized, &jpeg.Options{Quality: 82})
		} else {
			err = png.Encode(&output, resized)
		}
		if err != nil {
			return nil, nil, fmt.Errorf("encode %dx%d variant: %w", width, height, err)
		}
		variants = append(variants, ImageVariant{
			Name:      fmt.Sprintf("%dpx", width),
			Width:     width,
			SizeBytes: output.Len(),
		})
		encodedVariants = append(encodedVariants, output.Bytes())
	}

	return variants, encodedVariants, nil
}

func resizeNearest(src image.Image, width, height int) *image.NRGBA {
	dst := image.NewNRGBA(image.Rect(0, 0, width, height))
	bounds := src.Bounds()
	for y := 0; y < height; y++ {
		srcY := bounds.Min.Y + y*bounds.Dy()/height
		for x := 0; x < width; x++ {
			srcX := bounds.Min.X + x*bounds.Dx()/width
			dst.Set(x, y, color.NRGBAModel.Convert(src.At(srcX, srcY)))
		}
	}
	return dst
}
