package coach

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"morning30/internal/app"
	"morning30/internal/content"
	"morning30/internal/db"
)

func TestParentModeAudienceAndStaleEdits(t *testing.T) {
	uid := setup(t)
	if ParentContext(app.WorkoutAccess(uid)) {
		t.Fatal("adult program should use ordinary coach")
	}
	if err := app.DB.SaveFitnessProfile(uid, db.FitnessProfile{BirthYear: time.Now().Year() - 10, Child: true}); err != nil {
		t.Fatal(err)
	}
	if !ParentContext(app.WorkoutAccess(uid)) {
		t.Fatal("child should see the parent entry")
	}
	if _, err := LoadParentWorkout(uid, "ru"); err != ErrParentCourse {
		t.Fatalf("offer kids courses on adult program: %v", err)
	}
	if err := app.SelectReady(uid, "kids30", "ru"); err != nil {
		t.Fatal(err)
	}
	w, err := LoadParentWorkout(uid, "ru")
	if err != nil || len(w.Items) == 0 {
		t.Fatalf("child profile on kids course: %v", err)
	}
	if err := app.DB.SaveFitnessProfile(uid, db.FitnessProfile{BirthYear: time.Now().Year() - 35}); err != nil {
		t.Fatal(err)
	}
	if !ParentContext(app.WorkoutAccess(uid)) || app.AdultWorkout(uid) {
		t.Fatal("adult on kids course should use parent coach only")
	}
	before := app.UserProgram(uid)
	p, err := w.Suggest(context.Background(), Config{}, uid, "ru", 0, ParentReduce)
	if err != nil {
		t.Fatal(err)
	}
	if after := app.UserProgram(uid); !reflect.DeepEqual(before, after) {
		t.Fatal("preview modified workout")
	}
	if err := p.Apply(uid); err != nil {
		t.Fatal(err)
	}
	next := app.UserProgram(uid)
	if p.To.Value >= p.From.Value || next.Days[0].Items[0].Value >= before.Days[0].Items[0].Value {
		t.Fatal("expected a lower exercise dose")
	}
	before.Days[0].Items[0].Value = next.Days[0].Items[0].Value
	if !reflect.DeepEqual(before, next) {
		t.Fatal("edited more than one dose")
	}
	if err := p.Apply(uid); !errors.Is(err, ErrParentChanged) {
		t.Fatal("old preview may not reapply", err)
	}
	w, err = LoadParentWorkout(uid, "ru")
	if err != nil {
		t.Fatal(err)
	}
	p, err = w.Suggest(context.Background(), Config{}, uid, "ru", 0, ParentReduce)
	if err != nil {
		t.Fatal(err)
	}
	if err := app.RenameProgram(uid, "Manual edit"); err != nil {
		t.Fatal(err)
	}
	if err := p.Apply(uid); !errors.Is(err, ErrParentChanged) {
		t.Fatalf("manual edit was lost: %v", err)
	}
	w, err = LoadParentWorkout(uid, "ru")
	if err != nil {
		t.Fatal(err)
	}
	p, err = w.Suggest(context.Background(), Config{}, uid, "ru", 0, ParentReduce)
	if err != nil {
		t.Fatal(err)
	}
	if err := app.SelectReady(uid, "plank30", "ru"); err != nil {
		t.Fatal(err)
	}
	if err := p.Apply(uid); !errors.Is(err, ErrParentChanged) {
		t.Fatalf("applied preview to a different course: %v", err)
	}
}

type parentTransport func(*http.Request) (*http.Response, error)

func (f parentTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestParentCatalogRequestContainsOnlyPublicOptions(t *testing.T) {
	uid := setup(t)
	if err := app.SelectReady(uid, "kids30", "ru"); err != nil {
		t.Fatal(err)
	}
	if err := app.DB.SaveFitnessProfile(uid, db.FitnessProfile{BirthYear: time.Now().Year() - 9, Child: true, Concerns: "PRIVATE_CHILD_CONCERN"}); err != nil {
		t.Fatal(err)
	}
	if err := app.RenameProgram(uid, "PRIVATE_FAMILY_TITLE"); err != nil {
		t.Fatal(err)
	}
	// Select two realistic exercises with a choice of lower-difficulty public replacements.
	var sources []string
	for _, id := range content.Library() {
		ex, ok := publicKidsExercises()[id.ID]
		if ok && len(replacementOptions(ex, ParentLighter)) > 2 {
			sources = append(sources, id.ID)
		}
		if len(sources) == 2 {
			break
		}
	}
	if len(sources) < 2 {
		t.Fatal("public kids catalog lacks suitable exercises")
	}
	r := app.UserProgram(uid)
	r.Days[0].Items = nil
	for _, id := range sources {
		ex := publicKidsExercises()[id].def
		r.Days[0].Items = append(r.Days[0].Items, content.RItem{ID: id, Unit: ex.Unit, PerSide: ex.PerSide, Value: 9, Slot: content.Main, Round: 1})
	}
	if err := app.SaveCurrent(uid, r); err != nil {
		t.Fatal(err)
	}
	cust, _ := json.Marshal(map[string]any{sources[1]: map[string]any{
		"id": sources[1], "slot": "main", "unit": "reps", "content": map[string]any{"ru": map[string]string{"name": "PRIVATE_CUSTOM_NAME"}}}})
	if err := app.DB.SetCustomExercises(uid, string(cust)); err != nil {
		t.Fatal(err)
	}
	w, err := LoadParentWorkout(uid, "ru")
	if err != nil {
		t.Fatal(err)
	}
	if w.Items[1].CanLighten || w.Items[1].CanAvoidJumps {
		t.Fatal("user override should not be offered to the model")
	}
	cfg := Config{Key: "fake", BaseURL: "https://fixture.invalid", Model: "fixture"}
	public := publicKidsExercises()[sources[0]]
	ids := replacementOptions(public, ParentLighter)
	key := [4]string{cfg.BaseURL, cfg.Model, public.def.ID, string(ParentLighter)}
	parentRankings.Delete(key)
	t.Cleanup(func() { parentRankings.Delete(key) })
	chosen := ids[len(ids)-1]
	if chosen == sources[1] {
		chosen = ids[0]
	}
	calls := 0
	saved := httpClient
	t.Cleanup(func() { httpClient = saved })
	httpClient = &http.Client{Transport: parentTransport(func(req *http.Request) (*http.Response, error) {
		calls++
		raw, err := io.ReadAll(req.Body)
		if err != nil {
			return nil, err
		}
		var body struct {
			Messages []Message
			Tools    []any
		}
		if err := json.Unmarshal(raw, &body); err != nil {
			return nil, err
		}
		if len(body.Tools) != 0 || len(body.Messages) != 2 {
			t.Fatalf("unexpected messages/tools: %s", raw)
		}
		for _, marker := range []string{"PRIVATE_", "coach@b.com", "Аня", "kids30"} {
			if strings.Contains(string(raw), marker) {
				t.Fatalf("private marker in model request: %s", marker)
			}
		}
		// Exact equality also guards against disclosing current doses, the day,
		// custom overlays or any future accidental profile/history fields.
		var options []string
		for _, id := range ids {
			options = append(options, id+" "+publicKidsExercises()[id].name)
		}
		want := "An easier movement instead of " + public.name + ". Catalog options:\n" + strings.Join(options, "\n")
		if body.Messages[1].Content != want {
			t.Fatalf("private context reached the model request: %q", body.Messages[1].Content)
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(`{"choices":[{"message":{"content":"UNKNOWN, ` + chosen + `"}}]}`))}, nil
	})}
	if _, err := w.Suggest(context.Background(), cfg, uid, "ru", 1, ParentLighter); err != ErrParentOption || calls != 0 {
		t.Fatalf("custom source reached model: err=%v calls=%d", err, calls)
	}
	if _, err := w.Suggest(context.Background(), cfg, uid, "ru", 0, ParentGoal("PRIVATE_FREE_TEXT")); err != ErrParentOption || calls != 0 {
		t.Fatalf("arbitrary goal reached model: err=%v calls=%d", err, calls)
	}
	p, err := w.Suggest(context.Background(), cfg, uid, "ru", 0, ParentLighter)
	if err != nil || calls != 1 {
		t.Fatalf("model selection: %v calls=%d", err, calls)
	}
	if err := p.Apply(uid); err != nil {
		t.Fatal(err)
	}
	workout := app.UserProgram(uid)
	if got := workout.Days[0].Items[0]; got.ID != chosen || got.Value > 9 || content.IsJump(got.ID) {
		t.Fatalf("unapproved choice or increased dose: %+v", got)
	}
	if !slices.Equal(workout.Days[0].Items[1:], r.Days[0].Items[1:]) {
		t.Fatal("manual exercise changed")
	}
}

func TestParentNoJumpReplacementStaysInKidsFootwork(t *testing.T) {
	uid := setup(t)
	if err := app.SelectReady(uid, "kidsagility", "ru"); err != nil {
		t.Fatal(err)
	}
	w, err := LoadParentWorkout(uid, "ru")
	if err != nil {
		t.Fatal(err)
	}
	r := app.UserProgram(uid)
	idx := slices.IndexFunc(w.Items, func(item ParentItem) bool { return item.CanAvoidJumps })
	if idx < 0 {
		t.Fatal("expected a jump with a suitable alternative in the agility course")
	}
	p, err := w.Suggest(context.Background(), Config{}, uid, "ru", idx, ParentNoJumps)
	if err != nil {
		t.Fatal(err)
	}
	if err := p.Apply(uid); err != nil {
		t.Fatal(err)
	}
	before := r.Days[0].Items[idx]
	after := app.UserProgram(uid).Days[0].Items[idx]
	pub := publicKidsExercises()
	if !content.IsJump(before.ID) || content.IsJump(after.ID) || content.NeedsEquipment(after.ID) ||
		after.Value > before.Value || pub[after.ID].def.Difficulty > pub[before.ID].def.Difficulty ||
		before.Unit != after.Unit || before.PerSide != after.PerSide {
		t.Fatalf("unsuitable non-jumping alternative: %+v -> %+v", before, after)
	}
	squatOptions := replacementOptions(pub["IT38"], ParentLighter)
	if !slices.Contains(squatOptions, "IT73") || slices.Contains(squatOptions, "IT60") {
		t.Fatalf("a squat should have leg alternatives: %v", squatOptions)
	}
}
