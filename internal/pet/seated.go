package pet

import "image"

type seatedStyle struct {
	rightShoulder, leftShoulder spot
	rest, wave, bite            spot
	palette                     armPalette
	eyes                        [2]spot
	eyeTint                     [2]uint32
	eyeCover                    spot
	cheeks                      [3]armCurve
	icon                        image.Rectangle
}

var seatedStyles = map[Character]seatedStyle{
	Usagi: {
		rightShoulder: spot{636, 563}, leftShoulder: spot{1012, 565},
		rest: spot{1026, 643}, wave: spot{1145, 455}, bite: spot{851, 501},
		palette: usagiArmPalette,
		eyes:    [2]spot{{760, 414}, {903, 414}}, eyeTint: [2]uint32{0xfde6d1, 0xfee5d1},
		eyeCover: spot{33, 34},
		cheeks: [3]armCurve{
			{{570, 463}, {571, 529}, {620, 576}, {690, 600}},
			{{690, 600}, {780.67, 627.33}, {876.67, 626.67}, {978, 598}},
			{{978, 598}, {1036, 574}, {1074, 523}, {1080, 463}},
		},
		icon: image.Rect(536, 18, 1126, 608),
	},
	Hachiware: {
		rightShoulder: spot{642, 567}, leftShoulder: spot{1011, 566},
		rest: spot{1025, 642}, wave: spot{1145, 448}, bite: spot{842, 494},
		palette: armPalette{0xfbf4f0, 0x44251e, 0xfffaf6},
		eyes:    [2]spot{{749, 423}, {904, 423}}, eyeTint: [2]uint32{0xfcf5f2, 0xfcf5f2},
		eyeCover: spot{34, 34},
		cheeks: [3]armCurve{
			{{571, 467}, {578, 522}, {595, 559}, {665, 596}},
			{{665, 596}, {765, 620}, {903, 620}, {995, 596}},
			{{995, 596}, {1055, 563}, {1075, 520}, {1081, 467}},
		},
		icon: image.Rect(547, 143, 1105, 701),
	},
	Chiikawa: {
		rightShoulder: spot{640, 567}, leftShoulder: spot{1004, 566},
		rest: spot{1014, 642}, wave: spot{1116, 477}, bite: spot{845, 482},
		palette: armPalette{0xfcf5f3, 0x44251e, 0xfffaf7},
		eyes:    [2]spot{{753, 413}, {910, 413}}, eyeTint: [2]uint32{0xfbf5f3, 0xfaf4f2},
		eyeCover: spot{35, 34},
		cheeks: [3]armCurve{
			{{574, 465}, {578, 518}, {604, 559}, {665, 596}},
			{{665, 596}, {764, 622}, {901, 622}, {990, 596}},
			{{990, 596}, {1049, 560}, {1071, 518}, {1078, 465}},
		},
		icon: image.Rect(548, 158, 1102, 712),
	},
}
