package pet

import (
	"math"
	"testing"

	"github.com/fogleman/gg"
)

func TestUsagiPawIsOneRoundCap(t *testing.T) {
	// A horizontal, unbent arm isolates the cap from the pose and face mask.
	d := gg.NewContext(320, 180)
	arm := newUsagiArm(spot{42, 90}, spot{264, 90}, 0)
	drawUsagiArm(d, arm, usagiArmPalette)
	frame := d.Image()
	fillR, fillG, fillB, _ := rgba(usagiArmPalette.fill, 1).RGBA()
	for y := 50; y < 130; y++ {
		for x := int(arm.palm.x); x < 273; x++ {
			distance := math.Hypot(float64(x)+.5-arm.palm.x, float64(y)+.5-arm.palm.y)
			r, g, b, a := frame.At(x, y).RGBA()
			switch {
			case distance <= usagiPalmRadius-7:
				if a != 0xffff || r != fillR || g != fillG || b != fillB {
					t.Fatalf("paw is not a continuous fill at (%d,%d)", x, y)
				}
			case distance >= usagiPalmRadius+6:
				if a != 0 {
					t.Fatalf("paw has a protrusion beyond its round cap at (%d,%d)", x, y)
				}
			}
		}
	}
}
