package desktop

import (
	"runtime"
	"testing"
	"unsafe"

	"github.com/ward-sentry/GoOrbCompanion/internal/campaign"
)

func TestCampaignCardsFit(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	u := campaignWindow{}
	u.initCards()
	defer u.release()
	dc, _, _ := getDC.Call(0)
	defer releaseDC.Call(0, dc)
	for _, size := range [][3]int32{{3440, 1440, 29}, {2560, 1440, 29}, {1920, 1080, 22}, {1280, 720, 14}} {
		w, h := size[0], size[1]
		boxes := campaignBoxes(point{-w, 0}, w, h)
		b := boxes[2]
		if b.Left+b.Right+w < -1 || b.Left+b.Right+w > 1 || boxes[0].Left <= -w+inventoryWidth(h) || boxes[4].Right >= -inventoryWidth(h) || h-b.Bottom != size[2] {
			t.Fatal(size, boxes)
		}
		for i := 1; i < len(boxes); i++ {
			if boxes[i].Left <= boxes[i-1].Right {
				t.Fatal(size, boxes)
			}
		}
		u.resizeBuffer(int(b.Right-b.Left), int(b.Bottom-b.Top))
		if !u.buffer(dc) {
			t.Fatal("no GDI buffer")
		}
		for i, q := range campaign.Guide {
			if q.Action == "" {
				continue
			}

			u.slots[2] = i
			u.drawCard(2)
			pad := max(3, u.bufferWidth/24)
			for j, s := range []string{q.Zone, q.Action, q.Bonus} {
				if j == 2 && q.StoryID != "" {
					continue
				}
				width := u.bufferWidth - 2*pad
				if j == 0 && u.bufferWidth >= 160 {
					width -= 18
				}

				r := u.area(0, 0, width, 0)
				selectObject.Call(u.dc, u.fonts[u.wrappedFont(s, width, u.bufferHeight/2-2)])
				drawText.Call(u.dc, uintptr(unsafe.Pointer(wide(s))), ^uintptr(0), uintptr(unsafe.Pointer(&r)), 0xc10)
				if int(r.Bottom) > u.bufferHeight/2-2 || int(r.Right) > width {
					t.Errorf("%v %q needs %dx%d in %dx%d", size, s, r.Right, r.Bottom, width, u.bufferHeight/2-2)
				}
			}
		}
	}
}
