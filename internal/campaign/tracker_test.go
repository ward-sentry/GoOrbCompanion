package campaign

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestMonthlyTail(t *testing.T) {
	path := filepath.Join(t.TempDir(), "Client.txt")
	var tr Tracker
	now := time.Date(2026, 12, 24, 0, 0, 0, 0, time.Local)
	appendLog := func(s string) {
		t.Helper()
		f, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0600)
		if err != nil {
			t.Fatal(err)
		}
		if _, err = f.WriteString(s); err != nil {
			t.Fatal(err)
		}
		f.Close()
		if err = tr.Poll(path, now); err != nil {
			t.Fatal(err)
		}
	}
	const prefix = "2026/12/24 12:00:00 1 abc [INFO Client 7] "
	appendLog("2026/11/24 12:00:00 1 abc [INFO Client 7] : Old (Monk) is now level 7\n" + prefix + "Generating level 2 area \"G1_2\" with seed 12\n" + prefix + "#Test: Beira of the Rotten Pack: Feed!\n")
	if tr.Name != "" || tr.Events()["G1_2"].Encounter != "" {
		t.Fatal(tr)
	}
	appendLog(prefix + "Beira of the Rotten Pack: Feed!\n" + prefix + ": Hero (Monk) is now level 3")
	if tr.Name != "" {
		t.Fatal("partial line")
	}
	appendLog("\r\n" + prefix + "[SCENE] Set Source [Clearfell]\n" + prefix + "[SCENE] Set Source [Act 1]\n")
	if tr.Zone != "Clearfell" || tr.Name != "Hero" || tr.Events()["G1_2"].Encounter == "" || tr.Done(ByArea("G1_2")) {
		t.Fatal(tr)
	}
	tr.Toggle(ByArea("G1_2"))
	if Guide[tr.Ribbon()[2]].StoryID != "rust" {
		t.Fatal(tr.Ribbon()[2])
	}
	appendLog(prefix + "Async connecting to mos.login.pathofexile2.com:123\n" + prefix + ": Other (Monk) is now level 2\n")
	if tr.Done(ByArea("G1_2")) || tr.Area != "" {
		t.Fatal(tr)
	}
	appendLog(prefix + "Achivement stored: FRGemSkull1\n")
	if !tr.Done(ByArea("G1_12")) {
		t.Fatal("missing skull achievement")
	}
	appendLog(prefix + "Generating level 10 area \"G1_11\"\n" + prefix + ": You have received 2 Passive Skill Points.\n")
	if tr.Done(ByArea("G1_11")) {
		t.Fatal("wrong reward")
	}
	appendLog(prefix + ": You have received 2 Weapon Set Passive Skill Points.\n")
	if !tr.Done(ByArea("G1_11")) {
		t.Fatal(tr)
	}
	tr.Toggle(ByArea("G1_11"))
	if tr.Done(ByArea("G1_11")) {
		t.Fatal("manual override")
	}
	now = now.AddDate(0, 1, 0)
	appendLog("")
	if tr.Name != "" || len(tr.History) != 0 {
		t.Fatal(tr)
	}
	tr.Identify("Hero")
	if !tr.Done(ByArea("G1_2")) {
		t.Fatal("manual progress lost")
	}
}

func TestGuide(t *testing.T) {
	keys := map[string]bool{}
	var counts [7]int
	for i, q := range Guide {
		if keys[q.Key()] || (q.StoryID != "" && q.Opens == "") {
			t.Fatal(q)
		}
		keys[q.Key()] = true
		if (q.StoryID == "" && ByArea(q.Area) != i) || Act(q.Area) == 0 {
			t.Fatal(q)
		}
		if q.Reward == Points {
			counts[Act(q.Area)]++
			if pointsSource(q.Area) != q.Area {
				t.Fatal(q)
			}
		}
	}
	if counts != [7]int{0, 2, 2, 2, 2, 2, 2} {
		t.Fatal(counts)
	}
}

func TestRibbon(t *testing.T) {
	tr := Tracker{month: "2026/12/"}
	log := func(msg string) { tr.parse("2026/12/24 12:00:00 1 abc [INFO Client 7] " + msg) }
	enter := func(area string) { log(`Generating level 4 area "` + area + `"`) }
	check := func(id string) {
		t.Helper()
		i := tr.Ribbon()[2]
		if i < 0 || Guide[i].Key() != id {
			t.Fatalf("in %s want %s got %v", tr.Area, id, tr.Ribbon())
		}
	}
	log(": Hero (Monk) is now level 3")
	enter("G1_2")
	tr.Toggle(ByArea("G1_2"))
	enter("G1_4")
	check("story/rust")
	enter("G1_6")
	check("story/rust")
	enter("G1_5")
	log("The Rust King: Interloper!")
	check("story/rust")
	enter("G1_town")
	check("story/spikes")
	if Guide[tr.Ribbon()[3]].StoryID != "hood" {
		t.Fatal(tr.Ribbon())
	}
	spikes := tr.Ribbon()[2]
	tr.Toggle(spikes)
	check("story/hood")
	if got := tr.Ribbon(); Guide[got[0]].StoryID != "rust" || got[1] != spikes {
		t.Fatal(got)
	}
	tr.Toggle(spikes)
	check("story/spikes")
	enter("G1_4")
	check("story/hood")
	log("Una: Good. Now the others!")
	check("story/hood")
	enter("G1_town")
	check("story/hood")
	if !tr.ConfirmSeals() {
		t.Fatal("missing seal confirmation")
	}
	hood := tr.Ribbon()[2]
	tr.Toggle(hood)
	check("story/una")
	if tr.ConfirmSeals() {
		t.Fatal("already confirmed")
	}
	tr.Toggle(hood)
	enter("G1_6")
	check("story/una")
	log("Una: The old magicks still thrive! The way is open. Please, hurry.")
	enter("G1_7")
	check("story/draven")
	enter("G1_9")
	check("story/asinia")
	enter("G1_7")
	log("Lachlann the Lost: At last! It's open! Praise the First Ones!")
	check("story/gate")
	enter("G1_11")
	check("G1_11")
	enter("G1_13_2")
	check("G1_13_2")
	tr.Toggle(ByArea("G1_13_2"))
	check("story/executioner")
	enter("G1_14")
	check("G1_15")
	enter("G2_7")
	check("story/ruby")
	enter("G2_town")
	check("story/tusks")
	enter("G2_8")
	check("G2_8")
	enter("G3_2_2")
	check("story/drain")
	enter("G4_10")
	check("story/forge")
	enter("G5_14")
	check("story/nero")
	enter("G6_5")
	check("G6_5")
	enter("G_Endgame_Town")
	check("G_Endgame_Town")
}

func TestRibbonActTransitionAndMap(t *testing.T) {
	tr := Tracker{month: "2026/12/"}
	log := func(msg string) { tr.parse("2026/12/25 00:28:31 1 abc [INFO Client 7] " + msg) }
	enter := func(area string) { log(`Generating level 18 area "` + area + `" with seed 42`) }
	log(": Hero (Warrior) is now level 16")
	enter("G1_15")
	enter("G2_1")
	enter("G2_town")
	enter("G2_3a") // Early preview of Halani Gates, before the mine.
	enter("G2_10_1")
	enter("G2_10_2")
	enter("G2_town")
	log("[SCENE] Set Source [(unknown)]")
	log("[SCENE] Set Source [The Ardura Caravan]")
	log("[SCENE] Set Source [Act 1]")
	if tr.Name != "Hero" || tr.Area != "G2_town" {
		t.Fatal(tr.Name, tr.Area)
	}
	enter("G2_10_2")
	slots := tr.Ribbon()
	if slots[0] != -1 || Guide[slots[1]].StoryID != "rath" || Guide[slots[2]].StoryID != "risu" {
		t.Fatal(slots)
	}
	enter("G2_2")
	if !tr.done("story/risu") || Guide[tr.Ribbon()[2]].StoryID != "seal" {
		t.Fatal(tr.Ribbon())
	}
	enter("G2_12")
	for _, i := range tr.Ribbon() {
		if i >= 0 && Act(Guide[i].Area) != 2 {
			t.Fatal(tr.Ribbon())
		}
	}
	enter("G1_15")
	if !tr.done("story/geonor") {
		t.Fatal("lost act I history")
	}
}

func TestTombAttempts(t *testing.T) {
	tr := Tracker{month: "2026/12/"}
	log := func(msg string) { tr.parse("2026/12/24 21:46:48 1 abc [INFO Client 7] " + msg) }
	enter := func(area string) { log(`Generating level 8 area "` + area + `" with seed 42`) }
	const asinia = "Asinia, the Praetor's Consort: No escape!"
	const draven = "Draven, the Eternal Praetor: Yes, my beloved..."
	log(": Hero (Huntress) is now level 6")
	enter("G1_9")
	a := tr.Ribbon()[2]
	enter("G1_8")
	d := tr.Ribbon()[2]
	if Guide[a].StoryID != "asinia" || Guide[d].StoryID != "draven" {
		t.Fatal(a, d)
	}
	log(asinia)
	enter("G1_7")
	if tr.Done(a) || tr.Done(d) || tr.Ribbon()[2] != d {
		t.Fatal("summon or visit counted")
	}
	enter("G1_9")
	log(asinia)
	log(": Hero has been slain.")
	log(asinia)
	enter("G1_7")
	if tr.Done(a) {
		t.Fatal("death taunt counted")
	}
	enter("G1_9")
	log(asinia)
	enter("G1_town")
	enter("G1_7")
	if tr.Done(a) {
		t.Fatal("indirect return counted")
	}
	enter("G1_9")
	log(asinia)
	log(draven)
	enter("G1_7")
	if tr.Probable(a) == "" || tr.Done(d) || tr.Ribbon()[2] != d {
		t.Fatal(tr.Ribbon())
	}
	tr.Toggle(a)
	if tr.Done(a) || tr.Probable(a) != "" {
		t.Fatal("could not undo")
	}
	tr.Toggle(a)
	enter("G1_8")
	log(draven)
	enter("G1_7")
	if tr.Probable(d) == "" || Guide[tr.Ribbon()[2]].StoryID != "gate" {
		t.Fatal(tr.Ribbon())
	}
	log("Lachlann the Lost: At last! It's open! Praise the First Ones!")
	if !tr.Done(a) || !tr.Done(d) || tr.Probable(a) != "" || tr.Probable(d) != "" {
		t.Fatal("gate not confirmed")
	}
}

func TestRejoinWithoutLevelUp(t *testing.T) {
	tr := Tracker{month: "2026/12/"}
	log := func(msg string) { tr.parse("2026/12/24 12:00:00 1 abc [INFO Client 7] " + msg) }
	const login = "Async connecting to mos.login.pathofexile2.com:123"
	const wood = `Generating level 4 area "G1_4" with seed 12345`
	const clear = `Generating level 2 area "G1_2" with seed 98765`
	log(": Hero (Monk) is now level 3")
	tr.Toggle(ByArea("G1_2"))
	log(wood)
	log(login)
	log(wood)
	log(clear)
	log("[SCENE] Set Source [(unknown)]")
	log(login)
	log(clear)
	if tr.Profile() != "Hero" || tr.Name != "" || tr.Ribbon()[1] != ByArea("G1_2") || Guide[tr.Ribbon()[2]].StoryID != "rust" {
		t.Fatal(tr)
	}
	log("Achivement stored: FRGemSkull1")
	log(": Another (Monk) is now level 4")
	if tr.Done(ByArea("G1_2")) || !tr.Done(ByArea("G1_12")) || tr.History["Hero"]["G1_12"].Received != "" {
		t.Fatal(tr)
	}
	log(login)
	log(clear + "9")
	if tr.Profile() != "" {
		t.Fatal("different instance reused a profile")
	}
}
