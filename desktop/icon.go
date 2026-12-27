package main

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
)

func buildTrayIconPNG() []byte {
	const size = 22
	img := image.NewNRGBA(image.Rect(0, 0, size, size))
	indigo := color.NRGBA{R: 79, G: 70, B: 229, A: 255}
	white := color.NRGBA{R: 255, G: 255, B: 255, A: 255}

	for y := 2; y < size-2; y++ {
		for x := 2; x < size-2; x++ {
			img.SetNRGBA(x, y, indigo)
		}
	}

	for y := 6; y <= 15; y++ {
		img.SetNRGBA(7, y, white)
		img.SetNRGBA(8, y, white)
	}
	for step := 0; step <= 4; step++ {
		img.SetNRGBA(9+step, 10-step, white)
		img.SetNRGBA(10+step, 10-step, white)
		img.SetNRGBA(9+step, 11+step, white)
		img.SetNRGBA(10+step, 11+step, white)
	}

	var buf bytes.Buffer
	_ = png.Encode(&buf, img)
	return buf.Bytes()
}

func buildAppIconPNG() []byte {
	const size = 256
	img := image.NewNRGBA(image.Rect(0, 0, size, size))
	indigo := color.NRGBA{R: 79, G: 70, B: 229, A: 255}
	darkIndigo := color.NRGBA{R: 55, G: 48, B: 163, A: 255}
	white := color.NRGBA{R: 255, G: 255, B: 255, A: 255}

	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			if y > size/2 {
				img.SetNRGBA(x, y, darkIndigo)
			} else {
				img.SetNRGBA(x, y, indigo)
			}
		}
	}

	for y := 56; y < 200; y++ {
		for x := 64; x < 92; x++ {
			img.SetNRGBA(x, y, white)
		}
	}
	for i := 0; i < 72; i++ {
		for t := 0; t < 26; t++ {
			img.SetNRGBA(96+i, 128-i+t-13, white)
			img.SetNRGBA(96+i, 128+i+t-13, white)
		}
	}

	var buf bytes.Buffer
	_ = png.Encode(&buf, img)
	return buf.Bytes()
}
