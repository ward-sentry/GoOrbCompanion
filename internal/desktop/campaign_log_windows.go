package desktop

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode/utf16"
	"unsafe"

	"github.com/ward-sentry/GoOrbCompanion/internal/campaign"
	"github.com/ward-sentry/GoOrbCompanion/internal/localfile"
	"golang.org/x/sys/windows"
)

const defaultCampaignLog = "Client.txt"

func (u *campaignWindow) logSetting() string {
	return filepath.Join(filepath.Dir(u.savePath), "campaign-log.txt")
}

func (u *campaignWindow) loadLogPath() error {
	if u.logPath != "" {
		return nil
	} // Explicit -log wins for this run.
	data, err := os.ReadFile(u.logSetting())
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	u.logPath = strings.TrimSpace(string(data))
	if u.logPath == "" {
		u.logPath = defaultCampaignLog
	}
	return nil
}

func (u *campaignWindow) setLogPath(path string) error {
	if !filepath.IsAbs(path) || !strings.EqualFold(filepath.Base(path), "Client.txt") {
		return fmt.Errorf("Выберите файл Client.txt из папки logs игры.")
	}
	// Validate before replacing the current session or persisting the selection.
	next := campaign.Tracker{Manual: u.t.Manual}
	if err := next.Poll(path, time.Now()); err != nil {
		return fmt.Errorf("Не удалось прочитать лог. %w", err)
	}
	if err := localfile.Replace(u.logSetting(), []byte(path)); err != nil {
		return fmt.Errorf("Не удалось сохранить путь. %w", err)
	}
	if !strings.EqualFold(filepath.Clean(u.logPath), path) || u.offline {
		u.t = next
	}
	u.logPath, u.offline, u.pollAt = path, false, time.Time{}
	return nil
}

// OPENFILENAMEW for the native Windows file picker.
type campaignOpenFile struct {
	size                                 uint32
	owner, instance                      uintptr
	filter, customFilter                 *uint16
	maxCustomFilter, filterIndex         uint32
	file                                 *uint16
	maxFile                              uint32
	fileTitle                            *uint16
	maxFileTitle                         uint32
	initialDir, title                    *uint16
	flags                                uint32
	fileOffset, fileExtension            uint16
	defaultExt                           *uint16
	customData, hook, template, reserved uintptr
	reservedFlags, flagsEx               uint32
}

func (u *campaignWindow) chooseLog(owner uintptr) error {
	dll := windows.NewLazySystemDLL("comdlg32.dll")
	buf := make([]uint16, 32768)
	copy(buf, windows.StringToUTF16(filepath.Base(u.logPath)))
	filter := utf16.Encode([]rune("Лог Path of Exile 2 (Client.txt)\x00Client.txt\x00\x00"))
	dialog := campaignOpenFile{
		owner: owner, filter: &filter[0], filterIndex: 1,
		file: &buf[0], maxFile: uint32(len(buf)),
		initialDir: wide(filepath.Dir(u.logPath)), title: wide("Настройки · Выберите лог Path of Exile 2"),
		flags: 0x80000 | 0x1000 | 0x800 | 0x8 | 0x4, // Explorer, existing file and path, keep cwd, hide read-only
	}
	dialog.size = uint32(unsafe.Sizeof(dialog))
	if ok, _, _ := dll.NewProc("GetOpenFileNameW").Call(uintptr(unsafe.Pointer(&dialog))); ok == 0 {
		if code, _, _ := dll.NewProc("CommDlgExtendedError").Call(); code != 0 {
			return fmt.Errorf("Ошибка окна выбора файла Windows (0x%X).", code)
		}
		return nil // Cancel
	}
	return u.setLogPath(windows.UTF16ToString(buf))
}
