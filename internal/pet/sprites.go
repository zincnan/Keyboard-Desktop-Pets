package pet

import (
	"bytes"
	_ "embed"
	"fmt"
	"image"
	"math"
	"sync"

	"golang.org/x/image/webp"
)

const (
	spriteWidth  = 192
	spriteHeight = 208
)

//go:embed assets/blue-fish.webp
var whaleSheet []byte

//go:embed assets/CREDITS.txt
var credits string

//go:embed assets/blue-fish-LICENSE.txt
var whaleLicense string

func AssetCredits() string {
	return credits + "\n" + whaleLicense
}

type artwork struct {
	rows   [][]image.Image
	ground int
}

var loadWhaleArtwork = sync.OnceValues(func() (artwork, error) {
	whale, err := decodeArtwork(whaleSheet, 192, 11)
	if err != nil {
		return artwork{}, fmt.Errorf("蓝色大肥鱼帧图: %w", err)
	}
	return whale, nil
})

func decodeArtwork(data []byte, ground, rows int) (artwork, error) {
	sheet, err := webp.Decode(bytes.NewReader(data))
	if err != nil {
		return artwork{}, err
	}
	bounds := sheet.Bounds()
	if bounds.Dx() != 8*spriteWidth || bounds.Dy() != rows*spriteHeight {
		return artwork{}, fmt.Errorf("unexpected frame sheet dimensions %dx%d", bounds.Dx(), bounds.Dy())
	}
	atlas, ok := sheet.(interface {
		SubImage(image.Rectangle) image.Image
	})
	if !ok {
		return artwork{}, fmt.Errorf("frame sheet cannot be sliced")
	}

	result := artwork{rows: make([][]image.Image, rows), ground: ground}
	for row := range result.rows {
		for column := 0; column < 8; column++ {
			rect := image.Rect(column*spriteWidth, row*spriteHeight, (column+1)*spriteWidth, (row+1)*spriteHeight)
			cell := atlas.SubImage(rect)
			if hasSpritePixels(cell) {
				result.rows[row] = append(result.rows[row], cell)
			}
		}
		if len(result.rows[row]) == 0 {
			return artwork{}, fmt.Errorf("frame row %d is empty", row)
		}
	}
	return result, nil
}

func hasSpritePixels(cell image.Image) bool {
	bounds := cell.Bounds()
	for y := bounds.Min.Y; y < bounds.Max.Y; y += 3 {
		for x := bounds.Min.X; x < bounds.Max.X; x += 3 {
			if _, _, _, alpha := cell.At(x, y).RGBA(); alpha > 0x1000 {
				return true
			}
		}
	}
	return false
}

func (a artwork) frame(mood Mood, elapsed float64) image.Image {
	row, secondsPerFrame := 0, .22
	switch mood {
	case Greeting:
		row, secondsPerFrame = 3, .145
	case Snack:
		row, secondsPerFrame = 9, .16
	case Sleeping:
		row, secondsPerFrame = 6, .43
	}
	frames := a.rows[row]
	index := int(math.Max(0, elapsed) / secondsPerFrame)
	return frames[index%len(frames)]
}
