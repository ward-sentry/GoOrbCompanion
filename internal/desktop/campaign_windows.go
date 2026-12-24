package desktop

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"time"
	"unsafe"

	"github.com/ward-sentry/GoOrbCompanion/internal/campaign"
	"github.com/ward-sentry/GoOrbCompanion/internal/localfile"
	"github.com/ward-sentry/GoOrbCompanion/internal/version"
	"golang.org/x/sys/windows"
)

const cardStyle = 0x08080088 // WS_EX_NOACTIVATE | LAYERED | TOPMOST | TOOLWINDOW
const passThrough = 0x20

var (
	cardAlpha     = user.NewProc("SetLayeredWindowAttributes")
	cardStyleProc = user.NewProc("SetWindowLongPtrW")
	cardRegion    = gdi.NewProc("CreateRoundRectRgn")
)

type campaignWindow struct {
	updateResult chan updateResult
	probable     [2]bool
	confirmSeals bool
	canvas
	t                                   campaign.Tracker
	logPath, savePath                   string
	tray                                notifyIcon
	taskbar                             uintptr
	cards                               [5]uintptr
	slots                               [5]int
	boxes                               [5]rect
	game                                uintptr
	pollAt                              time.Time
	visible, interactive, offline, here bool
}

func RunCampaign(path string, updated bool) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if path != "" {
		absolute, err := filepath.Abs(path)
		if err != nil {
			showMessage("Настройки", err.Error(), 16)
			return
		}
		path = absolute
	}
	u := campaignWindow{logPath: path}
	if err := u.run(updated); err != nil && !updated {
		showMessage("GoOrb Companion", err.Error(), 16)
	}
}

func (u *campaignWindow) run(updated bool) error {
	lock, err := windows.CreateMutex(nil, true, wide("Local\\GoOrbCampaign"))
	if lock != 0 {
		defer windows.CloseHandle(lock)
	}
	existing := errors.Is(err, windows.ERROR_ALREADY_EXISTS)
	if existing && !updated {
		return errors.New("Оверлей уже запущен.")
	}
	if err != nil && !existing {
		return err
	}
	if !existing {
		defer windows.ReleaseMutex(lock)
	}
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	u.savePath = filepath.Join(filepath.Dir(exe), "campaign.json")
	if err := u.loadLogPath(); err != nil {
		return err
	}
	data, err := os.ReadFile(u.savePath)
	if err == nil {
		if err = json.Unmarshal(data, &u.t.Manual); err != nil {
			return fmt.Errorf("campaign.json: %w", err)
		}
	} else if !os.IsNotExist(err) {
		return err
	}
	if setDPI.Find() == nil {
		setDPI.Call(^uintptr(3))
	}
	var module windows.Handle
	if err = windows.GetModuleHandleEx(2, nil, &module); err != nil {
		return err
	}
	arrow, _, _ := loadCursor.Call(0, 32512)
	icon, _, _ := loadIcon.Call(uintptr(module), iconResource)
	wc := wndClass{callback: windows.NewCallback(u.proc), instance: uintptr(module), cursor: arrow, icon: icon, name: wide("GoOrbCampaign")}
	if ok, _, e := registerClass.Call(uintptr(unsafe.Pointer(&wc))); ok == 0 {
		return e
	}
	u.initCards()
	defer u.release()
	create := func(style uintptr) (uintptr, error) {
		h, _, e := createWindow.Call(style, uintptr(unsafe.Pointer(wc.name)), uintptr(unsafe.Pointer(wide("GoOrb Companion"))), 0x80000000, 0, 0, 1, 1, 0, 0, wc.instance, 0)
		if h == 0 {
			return 0, e
		}
		return h, nil
	}
	h, err := create(0x80)
	if err != nil {
		return err
	}
	defer destroyWindow.Call(h)
	for i := range u.cards {
		card, err := create(cardStyle | passThrough)
		if err != nil {
			return err
		}
		u.cards[i] = card
		defer destroyWindow.Call(card)
	}
	u.taskbar, _, _ = registerMessage.Call(uintptr(unsafe.Pointer(wide("TaskbarCreated"))))
	u.tray = notifyIcon{size: uint32(unsafe.Sizeof(u.tray)), hwnd: h, id: 1, flags: 7, callback: wmTray, icon: icon}
	copy(u.tray.tip[:], windows.StringToUTF16("GoOrb Companion  |  Alt + клик по карточке"))
	if ok, _, e := trayIcon.Call(0, uintptr(unsafe.Pointer(&u.tray))); ok == 0 {
		return e
	}
	defer trayIcon.Call(2, uintptr(unsafe.Pointer(&u.tray)))
	if ok, _, e := setTimer.Call(h, 1, 50, 0); ok == 0 {
		return e
	}
	if updated {
		if _, err := fmt.Fprintln(os.Stdout, version.Number); err != nil {
			return err
		}
		if existing {
			// The previous process owns the mutex until it receives our ready signal.
			status, err := windows.WaitForSingleObject(lock, 15000)
			if err != nil {
				return err
			}
			if status != windows.WAIT_OBJECT_0 && status != windows.WAIT_ABANDONED {
				return errors.New("update handoff timeout")
			}
			defer windows.ReleaseMutex(lock)
		}
	}
	if !updated && u.logPath == defaultCampaignLog {
		if err := u.chooseLog(h); err != nil {
			showMessage("Настройки", err.Error(), 16)
		}
	}
	var m message
	for {
		r, _, e := getMessage.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if int32(r) == -1 {
			return e
		}
		if r == 0 {
			return nil
		}
		translateMessage.Call(uintptr(unsafe.Pointer(&m)))
		dispatchMessage.Call(uintptr(unsafe.Pointer(&m)))
		// The 50 ms timer wakes this loop. Nested menu and dialog loops must
		// unwind before installing, or the child can time out on our mutex.
		if u.updateResult != nil && u.receiveUpdate() {
			return nil
		}
	}
}

func (u *campaignWindow) proc(h, msg, w, l uintptr) uintptr {
	switch msg {
	case wmEraseBackground:
		return 1
	case 0x21:
		return 3 // MA_NOACTIVATE
	case 0x113:
		u.tick(time.Now())
	case wmTray:
		if l == 0x205 || l == wmLeftUp {
			u.menu(h)
		}
	case u.taskbar:
		if h == u.tray.hwnd && msg != 0 {
			trayIcon.Call(0, uintptr(unsafe.Pointer(&u.tray)))
		}
	case wmPaint:
		var ps paintStruct
		dc, _, _ := beginPaint.Call(h, uintptr(unsafe.Pointer(&ps)))
		if i := slices.Index(u.cards[:], h); i >= 0 && u.buffer(dc) {
			u.drawCard(i)
			bitBlt.Call(dc, 0, 0, uintptr(u.bufferWidth), uintptr(u.bufferHeight), u.dc, 0, 0, 0x00cc0020)
		}
		endPaint.Call(h, uintptr(unsafe.Pointer(&ps)))
	case wmLeftUp:
		if i := slices.Index(u.cards[:], h); i >= 0 && u.interactive && u.slots[i] >= 0 {
			if u.t.Name == "" {
				u.menu(u.tray.hwnd)
			} else {
				u.toggle(u.slots[i])
			}
		}
	case wmDestroy:
		if h == u.tray.hwnd {
			postQuit.Call(0)
		}
	default:
		r, _, _ := defWindowProc.Call(h, msg, w, l)
		return r
	}
	return 0
}

func (u *campaignWindow) toggle(i int) {
	u.t.Toggle(i)
	if err := localfile.WriteJSON(u.savePath, u.t.Manual); err != nil {
		u.t.Toggle(i)
		showMessage("Не удалось сохранить отметку", err.Error(), 16)
	}
	u.pollAt = time.Time{}
}

func (u *campaignWindow) menu(h uintptr) {
	menu, _, _ := createMenu.Call()
	if menu == 0 {
		return
	}
	defer destroyMenu.Call(menu)
	name := u.t.Profile()
	if name == "" {
		name = "Выбрать героя"
	} else if u.t.Name == "" {
		name += " · подтвердить героя"
	}
	known := make(map[string]bool)
	for n := range u.t.History {
		known[n] = true
	}
	for n := range u.t.Manual {
		known[n] = true
	}
	names := slices.Sorted(maps.Keys(known))
	profiles, _, _ := createMenu.Call()
	addMenuItem(menu, 0x10, profiles, name)
	if len(names) == 0 {
		addMenuItem(profiles, 1, 0, "Имя появится при повышении уровня")
	}
	for i, n := range names {
		addMenuItem(profiles, 0, uintptr(i+100), n)
	}
	if u.offline {
		addMenuItem(menu, 1, 0, "Не удалось открыть Client.txt")
	}
	if tip := campaign.Steps[u.t.Area]; tip != "" {
		addMenuItem(menu, 1, 0, tip)
	}
	addMenuItem(menu, 0x800, 0, "")
	var sub uintptr
	act := 0
	for i, q := range campaign.Guide {
		if a := campaign.Act(q.Area); a != act {
			act = a
			sub, _, _ = createMenu.Call()
			addMenuItem(menu, 0x10, sub, fmt.Sprintf("Акт %d", act))
		}
		var flags uintptr
		if u.t.Probable(i) != "" {
			q.Reward += " (вероятно)"
		} else if u.t.Done(i) {
			flags = 8
		}
		addMenuItem(sub, flags, uintptr(i+1), q.Zone+"   ·   "+q.Reward)
	}
	addMenuItem(menu, 0x800, 0, "")
	addMenuItem(menu, 1, 0, "GoOrb Companion v"+version.Number)
	if u.updateResult != nil {
		addMenuItem(menu, 1, 0, "Обновление…")
	} else {
		addMenuItem(menu, 0, 97, "Проверить обновления")
	}
	addMenuItem(menu, 0, 98, "Настройки…")
	addMenuItem(menu, 0, 99, "Закрыть компаньон")
	p := cursor()
	setForeground.Call(h)
	id, _, _ := trackMenu.Call(menu, 0x102, uintptr(p.x), uintptr(p.y), 0, h, 0)
	postMessage.Call(h, 0, 0, 0)
	switch {
	case id == 97:
		u.requestUpdate(updateResult{})
	case id == 98:
		if err := u.chooseLog(h); err != nil {
			showMessage("Настройки · Путь не изменён", err.Error(), 16)
		}
	case id == 99:
		postQuit.Call(0)
	case id >= 100:
		u.t.Identify(names[id-100])
		u.pollAt = time.Time{}
	case id > 0:
		i := int(id) - 1
		q := campaign.Guide[i]
		text := q.Task + "\n\n" + q.Reward
		e := u.t.Events()[q.Key()]
		if stamp := u.t.Probable(i); stamp != "" {
			text += "\nВероятная победа · возврат на кладбище " + stamp
		} else if e.Received != "" {
			text += "\nЗапись в логе · " + e.Received
			if q.Reward == campaign.Points {
				text += " (источник предположительный)"
			}
		} else if e.Encounter != "" {
			text += "\nВстреча · " + e.Encounter
		}
		if u.t.Name == "" {
			showMessage(q.Zone, text+"\nВыбери персонажа в меню.", 0)
			return
		}
		action := "Отметить выполненным?"
		if u.t.Done(i) {
			action = "Снять отметку?"
		}
		if showMessage(q.Zone, text+"\n\n"+u.t.Name+" · "+action, 4) == 6 {
			u.toggle(i)
		}
	}
}
