package desktop

import (
	"math"
	"strings"
	"time"
	"unsafe"

	"github.com/ward-sentry/GoOrbCompanion/internal/campaign"
)

// Fit between both open side panels, keeping the third card on the centerline.
func campaignBoxes(origin point, w, h int32) (boxes [5]rect) {
	available := w - 2*(inventoryWidth(h)+h/64)
	gap := min(h/42, available/42)
	if available < 440 {
		gap = 3
		available = w - 2*(inventoryWidth(h)+4)
	}
	card := min(h*153/1000, (available-4*gap)/5)
	if card < 74 {
		return boxes
	}
	height := max(int32(74), h*42/1000)

	if card < 175 {
		height = max(height, 80)
	}
	if card < 90 {
		height = 102
	}
	bottom := origin.y + h - (h*2+50)/100
	for i := range boxes {
		x := origin.x + (w-card)/2 + int32(i-2)*(card+gap)
		boxes[i] = rect{Left: x, Top: bottom - height, Right: x + card, Bottom: bottom}
	}
	return boxes
}

func (u *campaignWindow) hideCards() {
	if u.visible {
		for _, h := range u.cards {
			showWindow.Call(h, 0)
		}
		u.visible = false
	}
}

func (u *campaignWindow) tick(now time.Time) {
	game := foreground()
	if game != u.game {
		u.hideCards()
		u.game = 0
		if !isGame(game) {
			return
		}
		u.game = game
		u.pollAt = time.Time{}
	}
	if game == 0 {
		return
	}
	if now.Before(u.pollAt) {
		if u.visible && u.here {
			u.pulse(now)
		}
		if u.visible {
			u.updateInput()
		}
		return
	}
	u.pollAt = now.Add(350 * time.Millisecond)
	var r rect
	var origin point
	if ok, _, _ := getClientRect.Call(game, uintptr(unsafe.Pointer(&r))); ok == 0 {
		u.hideCards()
		return
	}
	if ok, _, _ := clientToScreen.Call(game, uintptr(unsafe.Pointer(&origin))); ok == 0 {
		u.hideCards()
		return
	}
	boxes := campaignBoxes(origin, r.Right, r.Bottom)
	u.offline = u.logPath == defaultCampaignLog || u.t.Poll(u.logPath, now) != nil
	if u.offline || boxes[0].Right == boxes[0].Left || campaign.Act(u.t.Area) == 0 || foreground() != game {
		u.hideCards()
		return
	}
	slots := u.t.Ribbon()
	var probable [2]bool
	for i, idx := range slots[:2] {
		probable[i] = idx >= 0 && u.t.Probable(idx) != ""
	}
	confirm := u.t.ConfirmSeals()
	here := slots[2] >= 0 && campaign.Guide[slots[2]].Area == u.t.Area
	if !u.visible || boxes != u.boxes || slots != u.slots || here != u.here || confirm != u.confirmSeals || probable != u.probable {
		u.probable = probable
		u.confirmSeals = confirm
		u.boxes, u.slots, u.here = boxes, slots, here
		w, h := boxes[0].Right-boxes[0].Left, boxes[0].Bottom-boxes[0].Top
		u.resizeBuffer(int(w), int(h))
		for i, hwnd := range u.cards {
			b := boxes[i]
			a := uintptr(186)
			if i < 2 {
				a = 200
			}
			if i == 2 {
				a = 240
			}
			if slots[i] < 0 {
				a = 96
			}
			cardAlpha.Call(hwnd, 0, a, 2)
			region, _, _ := cardRegion.Call(0, 0, uintptr(w+1), uintptr(h+1), 12, 12)
			if region != 0 {
				if ok, _, _ := setWindowRgn.Call(hwnd, region, 0); ok == 0 {
					deleteObject.Call(region)
				}
			}
			setWindowPos.Call(hwnd, ^uintptr(0), uintptr(b.Left), uintptr(b.Top), uintptr(w), uintptr(h), 0x50)
			invalidate.Call(hwnd, 0, 0)
		}
		u.visible = true
	}
	u.updateInput()
	if here {
		u.pulse(now)
	}
}

func (u *campaignWindow) updateInput() {
	key, _, _ := keyState.Call(0x12) // Alt
	active := key&0x8000 != 0
	if active == u.interactive {
		return
	}
	u.interactive = active
	style := uintptr(cardStyle)
	if !active {
		style |= passThrough
	}
	for _, hwnd := range u.cards {
		cardStyleProc.Call(hwnd, ^uintptr(19), style)
	}
}

func (u *campaignWindow) pulse(now time.Time) {
	// A slow 2.8 s cycle keeps the objective legible even at the trough.
	phase := float64(now.UnixMilli()%2800) * 2 * math.Pi / 2800
	cardAlpha.Call(u.cards[2], 0, uintptr(226+28*math.Sin(phase)), 2)
}

func (u *campaignWindow) initCards() {
	u.init(96)
}

func (u *campaignWindow) drawCard(i int) {
	w, h := u.bufferWidth, u.bufferHeight
	idx := u.slots[i]
	if idx < 0 {
		u.fill(0, 0, w, h, 0x535961)
		u.fill(1, 1, w-2, h-2, 0x101419)
		u.text(0, 0, w, h, symbolFont, 0x87909b, "◇", true)
		return
	}
	q := campaign.Guide[idx]
	edge, bg, accent := uintptr(0x5e6671), uintptr(0x11161f), uintptr(0xc5d5e7)
	mark := "○"
	if q.StoryID != "" {
		mark = "»"
		accent = 0x94dcfc
	}
	if i < 2 {
		q.Action = strings.TrimPrefix(q.Action, "Убей ")
		edge, bg, accent, mark = 0x539f80, 0x092c25, 0x99f4bf, "✓"
		if u.probable[i] {
			q.Action = "Вероятная победа"
			edge, bg, accent, mark = 0xb9ed98, 0x345c34, 0xd3ffb2, "≈"
		}
	}
	if i == 2 {
		if q.StoryID == "hood" && u.confirmSeals {
			q.Zone = "Clearfell Encampment"
			q.Action = "Сдал Уне? Alt + ЛКМ"
			q.Bonus = "Три печати"
		}
		if q.StoryID == "spikes" && u.here {
			q.Action = "Шипы взяты? Alt + ЛКМ"
		}
		edge, bg, accent, mark = 0xc99d55, 0x2a2116, 0xffd88f, "◆"
		if u.here {
			edge, bg, accent = 0xffdc83, 0x473217, 0xffe6a3
		}
	}
	u.fill(0, 0, w, h, edge)
	u.fill(1, 1, w-2, h-2, bg)
	u.fill(0, 0, 3, h, accent)
	pad := max(3, w/24)
	split := h / 2
	titleY, titleH, detailY, detailH := 2, split-2, split-1, h-split-1
	if w >= 175 {
		// Montserrat includes generous internal leading. Only overlap the padding.
		split += 4
		titleY, titleH, detailY, detailH = -3, split+9, split-3, h-split+3
	}
	indent := 0
	if w >= 160 {
		indent = 18
		u.text(pad, 1, 16, split, symbolFont, accent, mark, true)
	}
	u.cardLine(pad+indent, titleY, w-2*pad-indent, titleH, white, q.Zone, titleFont, 7, 2, 3, wrapFont)
	detail := q.Action
	if q.StoryID == "" {
		detail = q.Bonus
		if i >= 2 {
			short := strings.TrimPrefix(q.Action, "Убей ") + " · " + strings.TrimSuffix(q.Bonus, " оружия")
			if width, _ := u.textSize(4, short); width <= w-2*pad-2 {
				detail = short
			}
		}
	}
	u.cardLine(pad, detailY, w-2*pad, detailH, accent, detail, detailFont, 4, 5, wrapFont)
}

func (u *campaignWindow) cardLine(x, y, w, h int, fg uintptr, s string, styles ...int) {
	for _, style := range styles {
		if width, height := u.textSize(style, s); width <= w-2 && height <= h {
			u.text(x, y, w, h, style, fg, s, false)
			return
		}
	}
	selectObject.Call(u.dc, u.fonts[u.wrappedFont(s, w, h)])
	textColor.Call(u.dc, color(fg))
	r := u.area(x, y, w, h)
	drawText.Call(u.dc, uintptr(unsafe.Pointer(wide(s))), ^uintptr(0), uintptr(unsafe.Pointer(&r)), 0x810)
}

func (u *campaignWindow) wrappedFont(s string, w, h int) int {
	for _, style := range []int{wrapFont, smallFont} {
		selectObject.Call(u.dc, u.fonts[style])
		r := u.area(0, 0, w, 0)
		drawText.Call(u.dc, uintptr(unsafe.Pointer(wide(s))), ^uintptr(0), uintptr(unsafe.Pointer(&r)), 0xc10)
		if int(r.Right) <= w && int(r.Bottom) <= h {
			return style
		}
	}
	return tinyFont
}
