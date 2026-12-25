package icon

import (
	"bytes"
	"image/png"
	"testing"
)

func TestPNG(t *testing.T) {
	if Parse("#4F46E5").B != 0xE5 {
		t.Fatal("parse")
	}
	for _, count := range []int{0, 7, 42, 500} {
		img, err := png.Decode(bytes.NewReader(PNG(Parse("#4F46E5"), count)))
		if err != nil || img.Bounds().Dx() != 32 {
			t.Fatal(count, err)
		}
	}
}
