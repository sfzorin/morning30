package pages

import (
	"testing"

	"morning30/internal/content"
)

func TestEditorViewAcceptsOnlyLatestChoiceAndValidDisclosure(t *testing.T) {
	raw := content.ResolveDemo().Marshal()
	st := editState{Day: 1, JSON: raw, Original: raw}
	latest := editorViewChoice{Sequence: 3, View: "6", Phase: "main", Index: 0}
	st = latest.apply(st, 30)
	if st.Day != 6 || st.Open != "day:0" || st.JSON != raw {
		t.Fatal("row did not open on day six")
	}
	if got := (editorViewChoice{Sequence: 2, View: "4"}).apply(st, 30); got != st {
		t.Fatal("stale choice replaced a later choice")
	}
	st = (editorViewChoice{Sequence: 4, View: "cooldown", Phase: "warmup", Index: 0}).apply(st, 30)
	if st.Open != "" || st.Scope != "cooldown" {
		t.Fatal("opened a phase outside the selected view")
	}
	st = (editorViewChoice{Sequence: 5, View: "warmup", Phase: "warmup", Index: 0}).apply(st, 30)
	if st.Open != "warmup:0" || st.Day != 6 {
		t.Fatal("shared phase changed the selected day")
	}
	st = (editorViewChoice{Sequence: 6, View: "1", Phase: "main", Index: 9999}).apply(st, 30)
	if st.Open != "" || st.JSON != raw {
		t.Fatal("invalid row changed the draft")
	}
}
