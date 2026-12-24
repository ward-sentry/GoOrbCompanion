package desktop

import (
	"context"
	"fmt"

	"github.com/ward-sentry/GoOrbCompanion/internal/update"
	"github.com/ward-sentry/GoOrbCompanion/internal/version"
	"golang.org/x/sys/windows"
)

type updateResult struct {
	release update.Release
	data    []byte
	err     error
}

// All UI and installation work stays on the window thread.
func (u *campaignWindow) requestUpdate(r updateResult) {
	if u.updateResult != nil {
		return
	}
	ch := make(chan updateResult, 1)
	u.updateResult = ch
	go func() {
		if r.release.Version == "" {
			r.release, r.err = update.Check(context.Background())
		} else {
			r.data, r.err = r.release.Download(context.Background())
		}
		ch <- r
	}()
}

// receiveUpdate returns true when the replacement is ready and we must exit.
func (u *campaignWindow) receiveUpdate() bool {
	var r updateResult
	select {
	case r = <-u.updateResult:
	default:
		return false
	}
	u.updateResult = nil
	title := "GoOrb Companion v" + version.Number
	if r.err == nil && r.data != nil {
		r.err = r.release.Install(r.data)
		if r.err == nil {
			return true
		}
	}
	if r.err != nil {
		if showMessage(title, "Ошибка обновления. "+r.err.Error()+"\n\nОткрыть страницу релизов GitHub?", windows.MB_YESNO|windows.MB_ICONWARNING) == 6 {
			_ = windows.ShellExecute(0, wide("open"), wide(update.LatestURL), nil, nil, 1)
		}
		return false
	}
	if r.release.Version == "" {
		showMessage(title, "Установлена последняя версия.", windows.MB_ICONINFORMATION)
		return false
	}
	msg := fmt.Sprintf("Доступна версия %s. Скачать Campaign.exe с GitHub и перезапустить компаньон? Настройки и прогресс сохранятся.", r.release.Version)
	if showMessage(title, msg, windows.MB_YESNO|windows.MB_ICONQUESTION|windows.MB_DEFBUTTON2) == 6 {
		u.requestUpdate(r)
	}
	return false
}
