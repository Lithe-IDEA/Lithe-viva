package componentdemo

import "github.com/vivaui/viva/gfx"

// The demos draw a few Lucide-style icons of their own; Viva ships no icon set.

func lucide(commands ...gfx.PathCommand) gfx.Icon {
	return gfx.Icon{ViewBox: 24, Stroke: 2, Cap: gfx.CapRound, Join: gfx.JoinRound, Commands: commands}
}

func circle(cx, cy, r float32) []gfx.PathCommand {
	const k = 0.5523
	return []gfx.PathCommand{
		gfx.MoveTo(cx+r, cy),
		gfx.CubicTo(cx+r, cy+r*k, cx+r*k, cy+r, cx, cy+r),
		gfx.CubicTo(cx-r*k, cy+r, cx-r, cy+r*k, cx-r, cy),
		gfx.CubicTo(cx-r, cy-r*k, cx-r*k, cy-r, cx, cy-r),
		gfx.CubicTo(cx+r*k, cy-r, cx+r, cy-r*k, cx+r, cy),
		gfx.ClosePath(),
	}
}

var (
	// infoIcon is a circled "i".
	infoIcon = lucide(append(circle(12, 12, 10),
		gfx.MoveTo(12, 16), gfx.LineTo(12, 12), gfx.MoveTo(12, 8), gfx.LineTo(12.01, 8))...)
	// alertIcon is a circled "!".
	alertIcon = lucide(append(circle(12, 12, 10),
		gfx.MoveTo(12, 8), gfx.LineTo(12, 12), gfx.MoveTo(12, 16), gfx.LineTo(12.01, 16))...)
	// folderIcon is an outlined folder.
	folderIcon = lucide(
		gfx.MoveTo(4, 20), gfx.LineTo(20, 20), gfx.CubicTo(21.1, 20, 22, 19.1, 22, 18), gfx.LineTo(22, 8),
		gfx.CubicTo(22, 6.9, 21.1, 6, 20, 6), gfx.LineTo(12.1, 6), gfx.LineTo(10.5, 3.9),
		gfx.CubicTo(10.1, 3.4, 9.6, 3.1, 9, 3.1), gfx.LineTo(4, 3.1),
		gfx.CubicTo(2.9, 3.1, 2, 4, 2, 5.1), gfx.LineTo(2, 18), gfx.CubicTo(2, 19.1, 2.9, 20, 4, 20), gfx.ClosePath())
)

// moreIcon is three dots.
var moreIcon = lucide(
	gfx.MoveTo(5, 12), gfx.LineTo(5.01, 12), gfx.MoveTo(12, 12), gfx.LineTo(12.01, 12), gfx.MoveTo(19, 12), gfx.LineTo(19.01, 12))

// The overflow list shows a toolbar of file actions, so each one needs a glyph
// of its own: an identical icon on every action would not show which ones stay
// in the row and which ones fold into the menu.
var (
	// uploadIcon is an arrow leaving a tray.
	uploadIcon = lucide(
		gfx.MoveTo(21, 15), gfx.LineTo(21, 19), gfx.CubicTo(21, 20.1, 20.1, 21, 19, 21), gfx.LineTo(5, 21),
		gfx.CubicTo(3.9, 21, 3, 20.1, 3, 19), gfx.LineTo(3, 15),
		gfx.MoveTo(17, 8), gfx.LineTo(12, 3), gfx.LineTo(7, 8), gfx.MoveTo(12, 3), gfx.LineTo(12, 15))
	// downloadIcon is an arrow entering a tray.
	downloadIcon = lucide(
		gfx.MoveTo(21, 15), gfx.LineTo(21, 19), gfx.CubicTo(21, 20.1, 20.1, 21, 19, 21), gfx.LineTo(5, 21),
		gfx.CubicTo(3.9, 21, 3, 20.1, 3, 19), gfx.LineTo(3, 15),
		gfx.MoveTo(7, 10), gfx.LineTo(12, 15), gfx.LineTo(17, 10), gfx.MoveTo(12, 15), gfx.LineTo(12, 3))
	// filePlusIcon is a document with a plus.
	filePlusIcon = lucide(
		gfx.MoveTo(15, 2), gfx.LineTo(6, 2), gfx.CubicTo(4.9, 2, 4, 2.9, 4, 4), gfx.LineTo(4, 20),
		gfx.CubicTo(4, 21.1, 4.9, 22, 6, 22), gfx.LineTo(18, 22), gfx.CubicTo(19.1, 22, 20, 21.1, 20, 20),
		gfx.LineTo(20, 7), gfx.ClosePath(),
		gfx.MoveTo(14, 2), gfx.LineTo(14, 6), gfx.CubicTo(14, 7.1, 14.9, 8, 16, 8), gfx.LineTo(20, 8),
		gfx.MoveTo(9, 15), gfx.LineTo(15, 15), gfx.MoveTo(12, 12), gfx.LineTo(12, 18))
	// folderPlusIcon is the outlined folder with a plus.
	folderPlusIcon = lucide(
		gfx.MoveTo(12, 10), gfx.LineTo(12, 16), gfx.MoveTo(9, 13), gfx.LineTo(15, 13),
		gfx.MoveTo(20, 20), gfx.CubicTo(21.1, 20, 22, 19.1, 22, 18), gfx.LineTo(22, 8),
		gfx.CubicTo(22, 6.9, 21.1, 6, 20, 6), gfx.LineTo(12.1, 6), gfx.CubicTo(11.5, 6, 10.9, 5.7, 10.4, 5.1),
		gfx.LineTo(9.6, 3.9), gfx.CubicTo(9.2, 3.2, 8.5, 3, 7.9, 3), gfx.LineTo(4, 3),
		gfx.CubicTo(2.9, 3, 2, 3.9, 2, 5), gfx.LineTo(2, 18), gfx.CubicTo(2, 19.1, 2.9, 20, 4, 20), gfx.ClosePath())
	// refreshIcon is two arrows chasing each other around a circle.
	refreshIcon = lucide(
		gfx.MoveTo(3, 12), gfx.CubicTo(3, 7, 7, 3, 12, 3), gfx.CubicTo(14.5, 3, 16.9, 4, 18.7, 5.7), gfx.LineTo(21, 8),
		gfx.MoveTo(21, 3), gfx.LineTo(21, 8), gfx.LineTo(16, 8),
		gfx.MoveTo(21, 12), gfx.CubicTo(21, 17, 17, 21, 12, 21), gfx.CubicTo(9.5, 21, 7.1, 20, 5.3, 18.3), gfx.LineTo(3, 16),
		gfx.MoveTo(8, 16), gfx.LineTo(3, 16), gfx.LineTo(3, 21))
	// starIcon is an outline star.
	starIcon = lucide(
		gfx.MoveTo(12, 2), gfx.LineTo(15.09, 8.26), gfx.LineTo(22, 9.27), gfx.LineTo(17, 14.14), gfx.LineTo(18.18, 21.02),
		gfx.LineTo(12, 17.77), gfx.LineTo(5.82, 21.02), gfx.LineTo(7, 14.14), gfx.LineTo(2, 9.27),
		gfx.LineTo(8.91, 8.26), gfx.ClosePath())
	// trashIcon is a bin with two slats.
	trashIcon = lucide(
		gfx.MoveTo(3, 6), gfx.LineTo(21, 6),
		gfx.MoveTo(19, 6), gfx.LineTo(19, 20), gfx.CubicTo(19, 21.1, 18.1, 22, 17, 22), gfx.LineTo(7, 22),
		gfx.CubicTo(5.9, 22, 5, 21.1, 5, 20), gfx.LineTo(5, 6),
		gfx.MoveTo(8, 6), gfx.LineTo(8, 4), gfx.CubicTo(8, 2.9, 8.9, 2, 10, 2), gfx.LineTo(14, 2),
		gfx.CubicTo(15.1, 2, 16, 2.9, 16, 4), gfx.LineTo(16, 6),
		gfx.MoveTo(10, 11), gfx.LineTo(10, 17), gfx.MoveTo(14, 11), gfx.LineTo(14, 17))
)
