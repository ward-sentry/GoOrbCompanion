package campaign

import (
	"slices"
	"strings"
)

// Entering a zone *behind* a gate establishes access, not a boss kill.
// Parallel objectives share a later checkpoint and cannot prove one another.
func (t *Tracker) advanceStory(signal, stamp string) {
	events := t.Events()
	through := 0
	for i := len(Guide) - 1; i >= 0; i-- {
		q := Guide[i]
		if q.StoryID == "" {
			continue
		}
		act := Act(q.Area)
		if signal == q.StoryID || slices.Contains(strings.Fields(q.Opens), signal) {
			switch q.StoryID {
			case "titans", "matiki", "well": // independent branches
			default:
				through = act
			}
		} else if through != act {
			continue
		}
		e := events[q.Key()]
		if e.Received == "" {
			e.Received = stamp
			events[q.Key()] = e
		}
	}
}

func (t *Tracker) visited(area string) bool {
	return t.Events()[area].Visit != "" || t.History[t.Profile()][area].Visit != ""
}

// Una's first seal line does not establish that the remaining seals were used.
func (t *Tracker) ConfirmSeals() bool {
	return t.Area == "G1_town" && !t.done("story/hood") &&
		(t.Events()["story/hood"].Encounter != "" || t.History[t.Profile()]["story/hood"].Encounter != "")
}

// Some destinations are accessible before the objective there is actionable.
func (t *Tracker) ready(q Quest, first string) bool {
	if q.StoryID == first {
		return true
	}
	switch q.StoryID {
	case "spikes", "hood", "una":
		return t.Events()["story/rust"].Encounter != "" || t.History[t.Profile()]["story/rust"].Encounter != "" || first == "spikes" || first == "hood"
	case "gate":
		return t.done("story/draven") && t.done("story/asinia")
	case "horn":
		return t.visited("G2_5_2") && t.visited("G2_4_3") && t.visited("G2_7")
	case "altar":
		return t.visited("G3_6_2")
	}
	return true
}

// Ribbon keeps the next objective centered even at the ends of the route.
func (t *Tracker) Ribbon() [5]int {
	slots := [5]int{-1, -1, -1, -1, -1}
	act := Act(t.Area)
	var todo []int
	first := ""
	start := 0
	for i, q := range Guide {
		if q.Action == "" || Act(q.Area) != act {
			continue
		}
		if t.Done(i) {
			slots[0], slots[1] = slots[1], i
			if q.StoryID != "" {
				start = i + 1
			}
			continue
		}
		if first == "" && q.StoryID != "" {
			first = q.StoryID
		}
		if q.Area == t.Area && slots[2] < 0 && t.ready(q, first) {
			slots[2] = i
		} else {
			todo = append(todo, i)
		}
	}
	// Leave missed rewards in the act menu instead of sending the player back.
	// Never skip an unfinished parallel story objective.
	pos := 2
	if slots[2] >= 0 {
		pos++
	}
	for _, i := range todo {
		if slots[2] >= 0 && i < slots[2] && Guide[slots[2]].StoryID != "" {
			// A local turn-in can be suggested before its prerequisites are confirmed.
			switch Guide[slots[2]].StoryID {
			case "spikes", "hood", "una", "gate", "horn", "altar":
				continue
			}
		}
		if i < start && Guide[i].StoryID == "" {
			continue
		}
		slots[pos] = i
		pos++
		if pos == len(slots) {
			break
		}
	}
	return slots
}
