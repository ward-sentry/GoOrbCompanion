package desktop

import (
	_ "embed"
	"log/slog"
	"sync"
	"unsafe"
)

//go:embed assets/montserrat/Montserrat-Regular.ttf
var montserratRegular []byte

//go:embed assets/montserrat/Montserrat-SemiBold.ttf
var montserratSemiBold []byte

//go:embed assets/montserrat/OFL.txt
var fontLicense string

// GDI copies the bytes and keeps the private faces until the process exits.
var cardFonts = sync.OnceValue(func() [2]string {
	names := [2]string{"Segoe UI", "Segoe UI Semibold"}
	for i, data := range [][]byte{montserratRegular, montserratSemiBold} {
		var count uint32
		handle, _, _ := addFontMemory.Call(uintptr(unsafe.Pointer(&data[0])), uintptr(len(data)), 0, uintptr(unsafe.Pointer(&count)))
		if handle != 0 && count > 0 {
			names[i] = [2]string{"Montserrat", "Montserrat SemiBold"}[i]
		} else {
			slog.Warn("could not register embedded font", "fallback", names[i])
		}
	}
	slog.Info("campaign fonts", "faces", names)
	return names
})

const (
	detailFont = 0 // 130% of the original 17 px, rounded
	titleFont  = 1 // 150% of the original 21 px, rounded
	wrapFont   = 6
	smallFont  = 8
	tinyFont   = 9
	symbolFont = 10
)

func (u *canvas) createFonts() {
	faces := cardFonts()
	for i, size := range [...]int{22, 32, 21, 18, 18, 15, 12, 26, 11, 9, 18} {
		name := faces[0]
		switch i {
		case titleFont, 2, 3, 7:
			name = faces[1]
		case wrapFont, smallFont, tinyFont:
			name = "Segoe UI Semibold"
		case symbolFont:
			name = "Segoe UI Symbol"
		}
		u.fonts[i], _, _ = font.Call(uintptr(-u.px(size)), 0, 0, 0, 400, 0, 0, 0, 1, 0, 0, 5, 0, uintptr(unsafe.Pointer(wide(name))))
	}
}

func (u *canvas) textSize(style int, s string) (int, int) {
	if s == "" {
		return 0, 0
	}
	selectObject.Call(u.dc, u.fonts[style])
	var r rect
	drawText.Call(u.dc, uintptr(unsafe.Pointer(wide(s))), ^uintptr(0), uintptr(unsafe.Pointer(&r)), 0xc20) // DT_CALCRECT | DT_SINGLELINE | DT_NOPREFIX
	return int(r.Right), int(r.Bottom)
}
