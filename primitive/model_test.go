package primitive

import (
	"image"
	"image/color"
	"testing"
)

func TestSubImage(t *testing.T) {
	parent := image.NewRGBA(image.Rect(0, 0, 8, 6))
	parent.SetRGBA(3, 2, color.RGBA{200, 40, 0, 255})
	parent.SetRGBA(4, 2, color.RGBA{0, 60, 100, 255})
	crop := parent.SubImage(image.Rect(3, 2, 5, 3))

	want := color.NRGBA{100, 50, 50, 255}
	if got := AverageImageColor(crop); got != want {
		t.Errorf("average color = %v, want %v", got, want)
	}

	model := NewModel(crop, MakeColor(want), 16, 1)
	for _, img := range []*image.RGBA{model.Target, model.Current, model.Workers[0].Buffer} {
		if img.Bounds() != image.Rect(0, 0, 2, 1) {
			t.Errorf("unexpected model bounds: %v", img.Bounds())
		}
	}
	for x := 0; x < 2; x++ {
		if got, want := model.Target.RGBAAt(x, 0), parent.RGBAAt(x+3, 2); got != want {
			t.Errorf("target pixel %d = %v, want %v", x, got, want)
		}
	}
}
