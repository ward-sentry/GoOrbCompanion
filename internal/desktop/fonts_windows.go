package desktop

import (
	_ "embed"
	"log/slog"
	"sync"
	"unicode/utf16"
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

const symbolFont = 8

func (u *canvas) createFonts() {
	faces := cardFonts()
	for i, size := range [...]int{17, 21, 12, 15, 15, 13, 12, 18, 16} {
		name := faces[0]
		switch i {
		case 1, 3, 4, 6, 7:
			name = faces[1]
		case symbolFont:
			name = "Segoe UI Symbol"
		}
		u.fonts[i], _, _ = font.Call(uintptr(-u.px(size)), 0, 0, 0, 400, 0, 0, 0, 1, 0, 0, 5, 0, uintptr(unsafe.Pointer(wide(name))))
	}
}

func (u *canvas) textWidth(style int, s string) int {
	if s == "" {
		return 0
	}
	selectObject.Call(u.dc, u.fonts[style])
	var extent point
	textExtent.Call(u.dc, uintptr(unsafe.Pointer(wide(s))), uintptr(utf16Len(s)), uintptr(unsafe.Pointer(&extent)))
	return (int(extent.x)*96 + u.dpi - 1) / u.dpi
}

func utf16Len(s string) int {
	n := 0
	for _, r := range s {
		n += utf16.RuneLen(r)
	}
	return n
}
