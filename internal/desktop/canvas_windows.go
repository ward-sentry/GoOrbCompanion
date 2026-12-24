package desktop

import (
	"log/slog"
	"unsafe"
)

// canvas owns the GDI back buffer and fonts for one window.
type canvas struct {
	dpi                       int
	bufferWidth, bufferHeight int
	fonts                     [symbolFont + 1]uintptr
	dc, bmp, old              uintptr
}

func (u *canvas) px(n int) int { return (n*u.dpi + 48) / 96 }

func (u *canvas) init(dpi int) {
	u.dpi = dpi
	u.createFonts()
}

func (u *canvas) release() {
	u.releaseBuffer()
	for i, f := range u.fonts {
		if f != 0 {
			deleteObject.Call(f)
			u.fonts[i] = 0
		}
	}
}
func (u *canvas) releaseBuffer() {
	if u.dc != 0 {
		selectObject.Call(u.dc, u.old)
		deleteObject.Call(u.bmp)
		deleteDC.Call(u.dc)
		u.dc = 0
	}
}
func (u *canvas) resizeBuffer(w, h int) {
	if u.bufferWidth != w || u.bufferHeight != h {
		u.releaseBuffer()
		u.bufferWidth, u.bufferHeight = w, h
	}
}

func (u *canvas) buffer(dc uintptr) bool {
	if u.dc == 0 {
		u.dc, _, _ = createDC.Call(dc)
		u.bmp, _, _ = bitmap.Call(dc, uintptr(u.bufferWidth), uintptr(u.bufferHeight))
		if u.dc == 0 || u.bmp == 0 {
			if u.bmp != 0 {
				deleteObject.Call(u.bmp)
			}
			if u.dc != 0 {
				deleteDC.Call(u.dc)
			}
			u.dc = 0
			slog.Error("GDI back buffer unavailable")
			return false
		}
		u.old, _, _ = selectObject.Call(u.dc, u.bmp)
		bgMode.Call(u.dc, 1)
	}
	return true
}

const white = 0xf1f3f5

func color(rgb uintptr) uintptr { return rgb>>16 | rgb&0xff00 | (rgb&255)<<16 }
func (u *canvas) area(x, y, w, h int) rect {
	return rect{Left: int32(u.px(x)), Top: int32(u.px(y)), Right: int32(u.px(x + w)), Bottom: int32(u.px(y + h))}
}
func (u *canvas) fill(x, y, w, h int, rgb uintptr) {
	r := u.area(x, y, w, h)
	brush, _, _ := stockObject.Call(18)
	brushColor.Call(u.dc, color(rgb))
	fillRect.Call(u.dc, uintptr(unsafe.Pointer(&r)), brush)
}
func (u *canvas) text(x, y, w, h, style int, rgb uintptr, s string, center bool) {
	r := u.area(x, y, w, h)
	selectObject.Call(u.dc, u.fonts[style])
	textColor.Call(u.dc, color(rgb))
	flags := uintptr(0x8824) // single line, vertical centre, ellipsis, literal ampersands
	if center {
		flags++
	}
	drawText.Call(u.dc, uintptr(unsafe.Pointer(wide(s))), ^uintptr(0), uintptr(unsafe.Pointer(&r)), flags)
}
