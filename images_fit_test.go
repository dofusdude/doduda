package main

import (
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"
)

func TestNearIconSize(t *testing.T) {
	for _, c := range []struct {
		w, h, target int
		want         bool
	}{
		{124, 124, 128, true}, {148, 148, 128, true}, {60, 60, 64, true}, {126, 126, 128, true},
		{256, 256, 128, false}, {32, 32, 84, false}, {152, 128, 64, false}, {64, 76, 32, false},
	} {
		if got := nearIconSize(c.w, c.h, c.target); got != c.want {
			t.Errorf("nearIconSize(%d, %d, %d) = %v, want %v", c.w, c.h, c.target, got, c.want)
		}
	}
}

func TestFitIcon(t *testing.T) {
	dir := t.TempDir()
	for _, size := range []int{124, 148} {
		path := filepath.Join(dir, "icon.png")
		src := image.NewNRGBA(image.Rect(0, 0, size, size))
		for i := range src.Pix {
			src.Pix[i] = 255
		}
		out, err := os.Create(path)
		if err != nil {
			t.Fatal(err)
		}
		if err := png.Encode(out, src); err != nil {
			t.Fatal(err)
		}
		out.Close()
		if err := fitIcon(path, 128); err != nil {
			t.Fatal(err)
		}
		file, err := os.Open(path)
		if err != nil {
			t.Fatal(err)
		}
		img, err := png.Decode(file)
		file.Close()
		if err != nil {
			t.Fatal(err)
		}
		if b := img.Bounds(); b.Dx() != 128 || b.Dy() != 128 {
			t.Fatalf("size %d: got %v, want 128x128", size, b)
		}
		corner := color.NRGBAModel.Convert(img.At(0, 0)).(color.NRGBA)
		center := color.NRGBAModel.Convert(img.At(64, 64)).(color.NRGBA)
		if center.A != 255 || (size < 128 && corner.A != 0) {
			t.Fatalf("size %d: unexpected pixels corner=%v center=%v", size, corner, center)
		}
	}
}
