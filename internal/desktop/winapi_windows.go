package desktop

import (
	"log/slog"
	"strings"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	user             = windows.NewLazySystemDLL("user32.dll")
	getDC            = user.NewProc("GetDC")
	releaseDC        = user.NewProc("ReleaseDC")
	shell            = windows.NewLazySystemDLL("shell32.dll")
	gdi              = windows.NewLazySystemDLL("gdi32.dll")
	registerClass    = user.NewProc("RegisterClassW")
	createWindow     = user.NewProc("CreateWindowExW")
	destroyWindow    = user.NewProc("DestroyWindow")
	defWindowProc    = user.NewProc("DefWindowProcW")
	getMessage       = user.NewProc("GetMessageW")
	translateMessage = user.NewProc("TranslateMessage")
	dispatchMessage  = user.NewProc("DispatchMessageW")
	postQuit         = user.NewProc("PostQuitMessage")
	postMessage      = user.NewProc("PostMessageW")
	registerMessage  = user.NewProc("RegisterWindowMessageW")
	loadCursor       = user.NewProc("LoadCursorW")
	loadIcon         = user.NewProc("LoadIconW")
	trayIcon         = shell.NewProc("Shell_NotifyIconW")
	createMenu       = user.NewProc("CreatePopupMenu")
	appendMenu       = user.NewProc("AppendMenuW")
	trackMenu        = user.NewProc("TrackPopupMenu")
	destroyMenu      = user.NewProc("DestroyMenu")
	getClientRect    = user.NewProc("GetClientRect")
	clientToScreen   = user.NewProc("ClientToScreen")
	keyState         = user.NewProc("GetAsyncKeyState")
	setWindowRgn     = user.NewProc("SetWindowRgn")
	getText          = user.NewProc("GetWindowTextW")
	cursorPos        = user.NewProc("GetCursorPos")
	setForeground    = user.NewProc("SetForegroundWindow")
	setTimer         = user.NewProc("SetTimer")
	setDPI           = user.NewProc("SetProcessDpiAwarenessContext")
	setWindowPos     = user.NewProc("SetWindowPos")
	showWindow       = user.NewProc("ShowWindow")
	invalidate       = user.NewProc("InvalidateRect")
	beginPaint       = user.NewProc("BeginPaint")
	endPaint         = user.NewProc("EndPaint")
	fillRect         = user.NewProc("FillRect")
	drawText         = user.NewProc("DrawTextW")
	createDC         = gdi.NewProc("CreateCompatibleDC")
	deleteDC         = gdi.NewProc("DeleteDC")
	bitmap           = gdi.NewProc("CreateCompatibleBitmap")
	selectObject     = gdi.NewProc("SelectObject")
	deleteObject     = gdi.NewProc("DeleteObject")
	bitBlt           = gdi.NewProc("BitBlt")
	font             = gdi.NewProc("CreateFontW")
	addFontMemory    = gdi.NewProc("AddFontMemResourceEx")
	textExtent       = gdi.NewProc("GetTextExtentPoint32W")
	stockObject      = gdi.NewProc("GetStockObject")
	brushColor       = gdi.NewProc("SetDCBrushColor")
	textColor        = gdi.NewProc("SetTextColor")
	bgMode           = gdi.NewProc("SetBkMode")
)

type point struct{ x, y int32 }
type rect = windows.Rect
type message struct {
	hwnd    uintptr
	msg     uint32
	w, l    uintptr
	time    uint32
	pt      point
	private uint32
}
type wndClass struct {
	style                              uint32
	callback                           uintptr
	extra, windowExtra                 int32
	instance, icon, cursor, background uintptr
	menu, name                         *uint16
}
type notifyIcon struct {
	size                uint32
	hwnd                uintptr
	id, flags, callback uint32
	icon                uintptr
	tip                 [128]uint16
	state, mask         uint32
	info                [256]uint16
	version             uint32
	title               [64]uint16
	infoFlags           uint32
	guid                windows.GUID
	balloon             uintptr
}
type paintStruct struct {
	dc              uintptr
	erase           int32
	area            rect
	restore, update int32
	reserved        [32]byte
}

func showMessage(title, text string, flags uint32) int32 {
	answer, err := windows.MessageBox(0, wide(text), wide(title), flags)
	if err != nil {
		slog.Warn("show message box", "error", err)
	}
	return answer
}

func wide(s string) *uint16 { p, _ := windows.UTF16PtrFromString(s); return p }
func foreground() uintptr   { return uintptr(windows.GetForegroundWindow()) }

func addMenuItem(menu, flags, id uintptr, label string) {
	label = strings.ReplaceAll(label, "&", "&&")
	appendMenu.Call(menu, flags, id, uintptr(unsafe.Pointer(wide(label))))
}
func cursor() point {
	var p point
	cursorPos.Call(uintptr(unsafe.Pointer(&p)))
	return p
}

// PoE 2's side panel is about 986 pixels wide at 1600 pixels of client height.
func inventoryWidth(height int32) int32 { return (height*986 + 800) / 1600 }

const (
	iconResource      = 1
	wmDestroy         = 0x02
	wmPaint           = 0x0f
	wmEraseBackground = 0x14
	wmLeftUp          = 0x202
	wmTray            = 0x8001
)
