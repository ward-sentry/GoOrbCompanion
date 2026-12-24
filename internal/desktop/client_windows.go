package desktop

import (
	"path/filepath"
	"strings"
	"unsafe"

	"golang.org/x/sys/windows"
)

func nativeGameWindow(h uintptr) bool {
	var class [64]uint16
	n, _ := windows.GetClassName(windows.HWND(h), &class[0], int32(len(class)))
	return windows.UTF16ToString(class[:n]) == "POEWindowClass"
}

func gameTitle(title string) bool {
	title = strings.ToLower(strings.Join(strings.Fields(title), " "))
	for _, name := range []string{"path of exile 2", "path of exile ii", "poe 2", "poe2", "패스 오브 엑자일 2", "流放之路2", "流亡黯道2"} {
		if rest, ok := strings.CutPrefix(title, name); ok && (rest == "" || strings.IndexByte(" -([:", rest[0]) >= 0) {
			return true
		}
	}
	return false
}

// PoE 1 shares both the executable name and the native window class.
// Without a PoE 2 title, require a version-specific executable or install folder.
func identifyClient(path string, native, titleOK bool) bool {
	exe := filepath.Base(path)
	name, ok := strings.CutSuffix(strings.ToLower(exe), ".exe")
	if !ok {
		return false
	}
	suffix, ok := strings.CutPrefix(name, "pathofexile")
	if !ok {
		return false
	}
	suffix, second := strings.CutPrefix(suffix, "2")
	suffix = strings.TrimPrefix(suffix, "_x64")
	suffix = strings.TrimSuffix(suffix, "_x64")
	suffix = strings.TrimPrefix(suffix, "_")
	switch suffix {
	case "", "steam", "egs", "epic", "kakao", "kg", "garena", "tencent":
	default:
		return false
	}
	if titleOK {
		return true
	}
	if !native {
		return false
	}
	for _, part := range strings.Split(strings.ToLower(filepath.Dir(path)), "\\") {
		switch strings.ReplaceAll(part, " ", "") {
		case "pathofexile2", "poe2":
			second = true
		}
	}
	return second
}

func isGame(h uintptr) bool {
	if h == 0 {
		return false
	}
	var title [256]uint16
	getText.Call(h, uintptr(unsafe.Pointer(&title[0])), uintptr(len(title)))
	caption := windows.UTF16ToString(title[:])
	native := nativeGameWindow(h)
	// Older clients were recognized by the exact English title alone.
	// Accept additional captions only on the game's own window class.
	if !native && !strings.EqualFold(strings.TrimSpace(caption), "Path of Exile 2") {
		return false
	}
	process, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, pid(h))
	if err != nil {
		return false
	}
	defer func() { _ = windows.CloseHandle(process) }()
	var buf [1024]uint16
	n := uint32(len(buf))
	if windows.QueryFullProcessImageName(process, 0, &buf[0], &n) != nil {
		return false
	}
	return identifyClient(windows.UTF16ToString(buf[:n]), native, gameTitle(caption))
}
func pid(h uintptr) uint32 {
	var id uint32
	if _, err := windows.GetWindowThreadProcessId(windows.HWND(h), &id); err != nil {
		return 0
	}
	return id
}
