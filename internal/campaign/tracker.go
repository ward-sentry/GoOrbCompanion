package campaign

import (
	"bufio"
	"bytes"
	"io"
	"os"
	"regexp"
	"strings"
	"time"
)

type Evidence struct{ Visit, Encounter, Probable, Received string }
type Tracker struct {
	tombBoss                                           string
	tombDeath                                          bool
	Area, Zone, Name                                   string
	History                                            map[string]map[string]Evidence
	Manual                                             map[string]map[string]bool
	pending                                            map[string]Evidence
	file                                               os.FileInfo
	offset                                             int64
	month, client                                      string
	instance, previousInstance, previousName, inferred string
}

var (
	header   = regexp.MustCompile(`^.{19} \d+ \w+ \[(?:DEBUG|INFO) Client (\d+)\] (.*)$`)
	level    = regexp.MustCompile(`^: ([^ ]+) \([^)]+\) is now level \d+$`)
	areaLine = regexp.MustCompile(`^Generating level \d+ area "([^"]+)"(?: with seed (\d+))?`)
)

func (t *Tracker) resetSession() {
	t.tombBoss, t.tombDeath = "", false
	if t.Area != "" {
		t.previousInstance, t.previousName = t.instance, t.Profile()
	}
	t.instance, t.inferred = "", ""
	t.Name, t.Area, t.Zone = "", "", ""
	t.pending = make(map[string]Evidence)
}

// A return to the same instance is a display hint only. Keep new events
// separate until a level-up or manual selection confirms the character.
func (t *Tracker) Profile() string {
	if t.Name != "" {
		return t.Name
	}
	return t.inferred
}

func (t *Tracker) Identify(name string) {
	if t.Name != "" && t.Name != name {
		t.tombBoss, t.tombDeath = "", false
	}
	if t.History == nil {
		t.History = make(map[string]map[string]Evidence)
	}
	if t.History[name] == nil {
		t.History[name] = make(map[string]Evidence)
	}
	t.Name = name
	for id, e := range t.pending {
		prev := t.History[name][id]
		if e.Visit != "" {
			prev.Visit = e.Visit
		}
		if e.Encounter != "" {
			prev.Encounter = e.Encounter
		}
		if e.Probable != "" {
			prev.Probable = e.Probable
		}
		if e.Received != "" {
			prev.Received = e.Received
		}
		t.History[name][id] = prev
	}
	t.pending = nil
}

func (t *Tracker) Events() map[string]Evidence {
	if t.Name == "" {
		return t.pending
	}
	return t.History[t.Name]
}

func (t *Tracker) Done(i int) bool {
	return t.done(Guide[i].Key())
}

// Probable returns the cemetery return time until the gate or a manual
// correction settles the result.
func (t *Tracker) Probable(i int) string {
	id := Guide[i].Key()
	name := t.Profile()
	if _, ok := t.Manual[name][id]; ok {
		return ""
	}
	e, prev := t.Events()[id], t.History[name][id]
	if e.Received != "" || prev.Received != "" {
		return ""
	}
	if e.Probable != "" {
		return e.Probable
	}
	return prev.Probable
}

func (t *Tracker) done(id string) bool {
	if v, ok := t.Manual[t.Profile()][id]; ok {
		return v
	}
	return t.earned(id)
}

func (t *Tracker) earned(id string) bool {
	// Renly only gives Runed Spikes in exchange for all three rune items.
	if id == "story/rust" && t.done("story/spikes") {
		return true
	}
	name := t.Profile()
	e, prev := t.Events()[id], t.History[name][id]
	return e.Received != "" || prev.Received != "" || e.Probable != "" || prev.Probable != ""
}

func (t *Tracker) Toggle(i int) {
	if t.Name == "" {
		return
	}
	if t.Manual == nil {
		t.Manual = make(map[string]map[string]bool)
	}
	if t.Manual[t.Name] == nil {
		t.Manual[t.Name] = make(map[string]bool)
	}
	id := Guide[i].Key()
	next := !t.Done(i)
	if next == t.earned(id) {
		delete(t.Manual[t.Name], id)
	} else {
		t.Manual[t.Name][id] = next
	}
}

func (t *Tracker) parse(line string) {
	if !strings.HasPrefix(line, t.month) {
		return
	}
	m := header.FindStringSubmatch(line)
	if m == nil {
		return
	}
	msg := m[2]
	// Opening the map or shop can also produce a temporary "(unknown)" scene.
	if t.client != m[1] || strings.HasPrefix(msg, "Async connecting to ") && strings.Contains(msg, ".login.") {
		t.resetSession()
		t.client = m[1]
	}
	stamp := line[8:10] + "." + line[5:7] + line[10:19]
	if l := level.FindStringSubmatch(msg); l != nil {
		t.Identify(l[1])
		return
	}
	events := t.Events()
	if a := areaLine.FindStringSubmatch(msg); a != nil {
		if a[1] == "G1_7" && t.tombBoss != "" && !t.tombDeath {
			e := events[t.tombBoss]
			e.Probable = stamp
			events[t.tombBoss] = e
		}
		t.tombBoss, t.tombDeath = "", false
		t.instance = ""
		if Act(a[1]) > 0 && !strings.HasSuffix(a[1], "_town") && a[2] != "" && a[2] != "0" && a[2] != "1" {
			t.instance = line[:10] + "/" + a[1] + "/" + a[2]
			if t.Area == "" && t.Name == "" && t.instance == t.previousInstance {
				t.inferred = t.previousName
			}
		}
		t.Area, t.Zone = a[1], a[1]
		t.advanceStory(t.Area, stamp)
		if Act(t.Area) != 0 {
			e := events[t.Area]
			e.Visit = stamp
			events[t.Area] = e
		}
		return
	}
	if z, ok := strings.CutPrefix(msg, "[SCENE] Set Source ["); ok && t.Zone == t.Area && !strings.HasPrefix(z, "(") {
		t.Zone = strings.TrimSuffix(z, "]")
		return
	}
	id := ""
	// Both bosses can speak in either tomb. Only count the resident boss,
	// and ignore post-death taunts until the next area load.
	if t.Area == "G1_8" || t.Area == "G1_9" {
		if victim, ok := strings.CutSuffix(msg, " has been slain."); ok && strings.HasPrefix(victim, ": ") && (t.Name == "" || victim == ": "+t.Name) {
			t.tombDeath = true
		}
		if !t.tombDeath {
			switch {
			case t.Area == "G1_8" && strings.HasPrefix(msg, "Draven, the Eternal Praetor: "):
				t.tombBoss = "story/draven"
			case t.Area == "G1_9" && strings.HasPrefix(msg, "Asinia, the Praetor's Consort: "):
				t.tombBoss = "story/asinia"
			}
		}
	}
	switch msg {
	case "Una: Good. Now the others!":
		if t.Area == "G1_4" {
			t.advanceStory("spikes", stamp)
			e := events["story/hood"]
			e.Encounter = stamp
			events["story/hood"] = e
		}
	case "Una: The old magicks still thrive! The way is open. Please, hurry.":
		if t.Area == "G1_6" {
			t.advanceStory("una", stamp)
		}
	case "Lachlann the Lost: At last! It's open! Praise the First Ones!":
		if t.Area == "G1_7" {
			t.advanceStory("asinia", stamp)
		}
	case ": You have received 2 Weapon Set Passive Skill Points.":
		id = pointsSource(t.Area)
		// A second book read in town may have come from a different act.
		if events[id].Received != "" {
			return
		}
	case "Achivement stored: FRGemSkull1":
		id = "G1_12"
	case "Achivement stored: FRGemSkull2":
		id = "G3_7"
	case "Achivement stored: FRGemSkull3":
		id = "G5_8_2"
	case "Achivement stored: FRAscend1":
		id = "G2_13"
	case "Achivement stored: FRAscend2":
		id = "G3_10"
	case ": " + t.Name + " has received +10% to [Resistances|Cold Resistance].":
		if t.Name != "" {
			id = "G1_2"
		}
	}
	if t.Area == "G1_5" && strings.HasPrefix(msg, "The Rust King: ") {
		e := events["story/rust"]
		e.Encounter = stamp
		events["story/rust"] = e
	}
	if id != "" {
		e := events[id]
		e.Received = stamp
		events[id] = e
	} else if i := ByArea(t.Area); i >= 0 && Guide[i].Speaker != "" && strings.HasPrefix(msg, Guide[i].Speaker+": ") {
		e := events[t.Area]
		e.Encounter = stamp
		events[t.Area] = e
	}
}

// Locate the month boundary from the end without parsing older sessions.
func monthStart(f *os.File, end int64, month string) (int64, error) {
	block := make([]byte, 64<<10)
	for end > 0 {
		start := max(0, end-int64(len(block)))
		n, err := f.ReadAt(block[:end-start], start)
		if err != nil {
			return 0, err
		}
		if !bytes.Contains(block[:n], []byte(month)) {
			return start, nil
		}
		end = start
	}
	return 0, nil
}

func (t *Tracker) Poll(path string, now time.Time) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return err
	}
	month := now.Format("2006/01/")
	if t.file == nil || !os.SameFile(info, t.file) || info.Size() < t.offset || month != t.month {
		start, err := monthStart(f, info.Size(), month)
		if err != nil {
			return err
		}
		*t = Tracker{Manual: t.Manual, month: month, offset: start, file: info}
	}
	if info.Size() == t.offset {
		return nil
	}
	reader := bufio.NewReader(io.NewSectionReader(f, t.offset, info.Size()-t.offset))
	for {
		line, err := reader.ReadString('\n')
		if err == io.EOF {
			return nil
		} // Retry an unfinished line on the next poll.
		if err != nil {
			return err
		}
		t.offset += int64(len(line))
		t.parse(strings.TrimRight(line, "\r\n"))
	}
}
