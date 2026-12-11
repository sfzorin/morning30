package pages

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"morning30/assets"
	"morning30/internal/app"
	"morning30/internal/auth"
	"morning30/internal/coach"
	"morning30/internal/db"
	h "morning30/internal/htmlx"
	"morning30/internal/i18n"
)

type coachLine struct {
	ID       int64
	Mine     bool
	Text     string
	Changes  []coach.Change
	CanUndo  bool
	Undone   bool
	Reported bool
}

type coachView struct {
	Lines []coachLine
	Err   string
}

const (
	coachMaxText = 600
	coachKeep    = 50
	coachMemory  = 24 * time.Hour
)

func coachProgramID(userID int64) int64 { return app.DB.CurrentSelected(userID) }

func loadCoach(userID int64) coachView {
	rows, err := app.DB.CoachMessages(userID, coachProgramID(userID), coachKeep)
	if err != nil {
		log.Printf("coach history %d: %v", userID, err)
	}
	var v coachView
	lastEdit := -1
	for i, m := range rows {
		line := coachLine{ID: m.ID, Mine: m.Role == "user", Text: m.Text, Undone: m.Undone, Reported: m.Reported}
		if m.Changes != "" {
			_ = json.Unmarshal([]byte(m.Changes), &line.Changes)
		}
		if m.Undo != "" && len(line.Changes) > 0 && !m.Undone {
			lastEdit = i
		}
		v.Lines = append(v.Lines, line)
	}
	if lastEdit >= 0 {
		v.Lines[lastEdit].CanUndo = true
		for _, l := range v.Lines[lastEdit+1:] {
			if !l.Mine && len(l.Changes) > 0 {
				v.Lines[lastEdit].CanUndo = false
			}
		}
	}
	return v
}

func coachEligibility(userID int64, cfg coach.Config) app.WorkoutEligibility {
	access := app.WorkoutAccess(userID)
	if !coach.ParentContext(access) && !cfg.Enabled() {
		return app.WorkoutUnavailable
	}
	return access
}

func coachTitleKey(access app.WorkoutEligibility) string {
	if coach.ParentContext(access) {
		return "coach.parent_title"
	}
	return "coach.title"
}

type storedParentProposal struct {
	userID   int64
	index    int
	proposal *coach.ParentProposal
	expires  time.Time
}

var (
	parentProposalsMu sync.Mutex
	parentProposals   = map[string]storedParentProposal{}
)

func storeParentProposal(userID int64, idx int, p *coach.ParentProposal) string {
	tok, err := auth.NewToken()
	if err != nil {
		return ""
	}
	now := time.Now()
	parentProposalsMu.Lock()
	defer parentProposalsMu.Unlock()
	for k, v := range parentProposals {
		if now.After(v.expires) {
			delete(parentProposals, k)
		}
	}
	parentProposals[tok] = storedParentProposal{
		userID:   userID,
		index:    idx,
		proposal: p,
		expires:  now.Add(15 * time.Minute),
	}
	return tok
}

func loadParentProposal(userID int64, tok string, consume bool) (storedParentProposal, bool) {
	if tok == "" {
		return storedParentProposal{}, false
	}
	now := time.Now()
	parentProposalsMu.Lock()
	defer parentProposalsMu.Unlock()
	v, ok := parentProposals[tok]
	if !ok || v.userID != userID || now.After(v.expires) {
		if ok && now.After(v.expires) {
			delete(parentProposals, tok)
		}
		return storedParentProposal{}, false
	}
	if consume {
		delete(parentProposals, tok)
	}
	return v, true
}

type parentCoachState struct {
	Open     bool
	Index    int
	Workout  *coach.ParentWorkout
	Preview  *coach.ParentProposal
	Token    string
	Message  string
}

func buildParentCoachState(r *http.Request, userID int64, l i18n.Lang) parentCoachState {
	q := r.URL.Query()
	if q.Get("parent") != "1" {
		return parentCoachState{}
	}
	w, err := coach.LoadParentWorkout(userID, l)
	st := parentCoachState{Open: true, Index: -1, Workout: w, Message: q.Get("msg")}
	if err == coach.ErrParentCourse {
		st.Message = "coach.parent_kids"
		return st
	}
	if err != nil {
		st.Message = "coach.error"
		return st
	}
	if idx, err := strconv.Atoi(q.Get("idx")); err == nil && w != nil && idx >= 0 && idx < len(w.Items) {
		st.Index = idx
	}
	if tok := q.Get("proposal"); tok != "" {
		if sp, ok := loadParentProposal(userID, tok, false); ok && w != nil && sp.index >= 0 && sp.index < len(w.Items) {
			st.Index = sp.index
			st.Preview = sp.proposal
			st.Token = tok
		}
	}
	return st
}

func (s *server) handleCoachGet(w http.ResponseWriter, r *http.Request, sess auth.Session) {
	errKey := r.URL.Query().Get("err")
	s.renderCoachScreen(w, r, sess, errKey)
}

func (s *server) renderCoachScreen(w http.ResponseWriter, r *http.Request, sess auth.Session, errKey string) {
	cfg := coach.FromEnv()
	l := i18n.Lang(sess.Lang)
	access := coachEligibility(sess.UserID, cfg)
	title := i18n.T(l, coachTitleKey(access))

	var content h.Node
	if access == app.WorkoutEligible {
		content = coachChatView(sess, l, cfg, errKey)
	} else {
		content = coachAccessNoticeView(r, sess, l, cfg, access, errKey)
	}

	body := h.Main(
		h.Class("screen coach"),
		h.Div(
			h.Class("lib-head"),
			h.A(h.Class("lib-back"), h.Href("/program"), h.Data("swap", "push"), h.Data("back-paths", "/ /program"), h.AriaLabel(i18n.T(l, "workout.prev")), icon("back", false)),
			h.Div(
				h.H1(h.Text(title)),
				h.P(h.Class("coach-sub"), h.Text(app.ProgramTitle(sess.UserID, sess.Lang))),
			),
		),
		content,
	)
	s.renderDoc(w, sess, title, body)
}

func coachAccessNoticeView(r *http.Request, sess auth.Session, l i18n.Lang, cfg coach.Config, access app.WorkoutEligibility, errKey string) h.Node {
	if access == app.WorkoutNeedsAge {
		return h.Form(
			h.Method("post"),
			h.Action("/coach/age"),
			h.Class("coach-permission"),
			h.Data("swap", "replace"),
			h.P(h.Text(i18n.T(l, "coach.age_prompt"))),
			h.Label(
				h.Span(h.Class("fit-label"), h.Text(i18n.T(l, "fitness.age"))),
				h.Input(h.Class("text-input"), h.Type("number"), h.Attr("inputmode", "numeric"), h.Name("age"), h.Attr("min", "3"), h.Attr("max", "110"), h.Required(true)),
			),
			h.If(errKey != "", h.P(h.Class("err"), h.Role("alert"), h.Text(i18n.T(l, errKey)))),
			h.Button(h.Class("btn primary"), h.Type("submit"), h.Text(i18n.T(l, "home.continue"))),
		)
	}
	if coach.ParentContext(access) {
		return parentCoachViewNode(r, sess, l, cfg)
	}
	return h.Div(h.Class("coach-permission"), h.P(h.Text(i18n.T(l, "coach.off"))))
}

func coachChatView(sess auth.Session, l i18n.Lang, cfg coach.Config, errKey string) h.Node {
	recipients := cfg.Recipients()
	allowed := recipients != "" && app.DB.CoachConsent(sess.UserID) == recipients
	v := loadCoach(sess.UserID)
	if errKey != "" {
		v.Err = errKey
	}
	examples := []string{i18n.T(l, "coach.ex1"), i18n.T(l, "coach.ex2"), i18n.T(l, "coach.ex3")}

	var threadItems []h.Node
	threadItems = append(threadItems, h.Class("coach-thread"))
	if len(v.Lines) == 0 {
		threadItems = append(threadItems, h.P(h.Class("coach-lead"), h.Text(i18n.T(l, "coach.lead"))))
		if allowed {
			exBtns := make([]h.Node, 0, len(examples)+1)
			exBtns = append(exBtns, h.Class("coach-examples"))
			for _, ex := range examples {
				exBtns = append(exBtns, h.Form(
					h.Method("post"),
					h.Action("/coach/ask"),
					h.DataFlag("coach-ask", true),
					h.Style("display:contents"),
					h.Input(h.Type("hidden"), h.Name("text"), h.Value(ex)),
					h.Button(h.Class("chip-btn"), h.Type("submit"), h.Text(ex)),
				))
			}
			threadItems = append(threadItems, h.Div(exBtns...))
		}
	}

	for _, line := range v.Lines {
		if line.Mine {
			threadItems = append(threadItems, h.Div(h.Class("bubble me"), h.Text(line.Text)))
			continue
		}
		var changesNode h.Node
		if len(line.Changes) > 0 {
			changesNode = h.Ul(
				h.Class(coachChangesClass(line.Undone)),
				h.Map(line.Changes, func(ch coach.Change) h.Node {
					return h.Li(coachChangeNode(l, ch))
				}),
			)
		}
		var undoNode h.Node
		if line.CanUndo {
			undoNode = h.Form(
				h.Method("post"),
				h.Action("/coach/undo"),
				h.Data("swap", "replace"),
				h.DataFlag("noscroll", true),
				h.Style("display:contents"),
				h.Input(h.Type("hidden"), h.Name("id"), h.Value(strconv.FormatInt(line.ID, 10))),
				h.Button(h.Class("coach-undo"), h.Type("submit"), h.Text(i18n.T(l, "coach.undo"))),
			)
		} else if line.Undone {
			undoNode = h.P(h.Class("coach-undone"), h.Text(i18n.T(l, "coach.undone")))
		}
		var reportNode h.Node
		if line.Reported {
			reportNode = h.P(h.Class("coach-undone"), h.Role("status"), h.Text(i18n.T(l, "coach.reported")))
		} else {
			reportNode = h.Form(
				h.Method("post"),
				h.Action("/coach/report"),
				h.Data("swap", "replace"),
				h.DataFlag("noscroll", true),
				h.Style("display:contents"),
				h.Input(h.Type("hidden"), h.Name("id"), h.Value(strconv.FormatInt(line.ID, 10))),
				h.Button(h.Class("coach-undo"), h.Type("submit"), h.Text(i18n.T(l, "coach.report"))),
			)
		}

		threadItems = append(threadItems, h.Div(
			h.Class("bubble ai"),
			h.P(h.Text(line.Text)),
			changesNode,
			undoNode,
			reportNode,
		))
	}

	if v.Err != "" {
		threadItems = append(threadItems, h.P(h.Class("err"), h.Role("alert"), h.Text(coachErr(l, v.Err))))
	}
	threadItems = append(threadItems, h.InlineScript(assets.CoachScroll))

	var bottom h.Node
	if allowed {
		bottom = h.Form(
			h.Method("post"),
			h.Action("/coach/ask"),
			h.Class("coach-input"),
			h.Attr("autocomplete", "off"),
			h.DataFlag("coach-ask", true),
			h.Input(
				h.Class("text-input"),
				h.Name("text"),
				h.Type("text"),
				h.AttrInt("maxlength", coachMaxText),
				h.Placeholder(i18n.T(l, "coach.placeholder")),
				h.AriaLabel(i18n.T(l, "coach.placeholder")),
			),
			h.Button(
				h.Class("coach-send"),
				h.Type("submit"),
				h.AriaLabel(i18n.T(l, "coach.send")),
				icon("up", false),
			),
		)
	} else {
		bottom = h.Div(
			h.Class("coach-permission"),
			h.P(h.Text(i18n.Tf(l, "coach.permission", recipients))),
			h.A(h.Href("/privacy?lang="+string(l)), h.Text(i18n.T(l, "app.privacy"))),
			h.Form(
				h.Method("post"),
				h.Action("/coach/consent"),
				h.Data("swap", "replace"),
				h.Style("display:contents"),
				h.Button(h.Class("btn primary"), h.Type("submit"), h.Text(i18n.T(l, "coach.allow"))),
			),
		)
	}

	return h.Frag(
		h.Div(threadItems...),
		bottom,
	)
}

func coachChangesClass(undone bool) string {
	if undone {
		return "coach-changes undone"
	}
	return "coach-changes"
}

func coachErr(l i18n.Lang, key string) string {
	if key == "coach.limit" {
		return i18n.Tf(l, key, coach.DailyLimit)
	}
	return i18n.T(l, key)
}

func coachDays(l i18n.Lang, days []int) string {
	switch {
	case len(days) == 0:
		return ""
	case len(days) >= 30:
		return i18n.T(l, "coach.all_days")
	case len(days) == 1:
		return i18n.Tf(l, "fmt.day", days[0])
	}
	return i18n.Tf(l, "coach.days", coach.DayRanges(days))
}

func coachPart(l i18n.Lang, part string) string {
	switch part {
	case "warmup":
		return i18n.T(l, "workout.warmup")
	case "cooldown":
		return i18n.T(l, "workout.cooldown")
	case "main":
		return i18n.T(l, "workout.main")
	}
	return ""
}

func coachChangeNode(l i18n.Lang, ch coach.Change) h.Node {
	days := coachDays(l, ch.Days)
	prefix := days
	if part := coachPart(l, ch.Part); part != "" {
		prefix = days + ", " + strings.ToLower(part)
	}
	switch ch.Kind {
	case "replace":
		return h.Frag(h.Span(h.Class("muted"), h.Text(prefix+": ")), h.Text(ch.From+" "), icon("to", false), h.Text(" "+ch.To))
	case "add":
		return h.Frag(h.Span(h.Class("muted"), h.Text(prefix+": ")), h.Text(i18n.Tf(l, "coach.added", ch.To)))
	case "remove":
		return h.Frag(h.Span(h.Class("muted"), h.Text(prefix+": ")), h.Text(i18n.Tf(l, "coach.removed", ch.To)))
	case "dose":
		if ch.Pct != 0 {
			return h.Frag(h.Span(h.Class("muted"), h.Text(days+": ")), h.Text(fmt.Sprintf("%s %+d%%", ch.To, ch.Pct)))
		}
		return h.Frag(h.Span(h.Class("muted"), h.Text(days+": ")), h.Text(fmt.Sprintf("%s %d ", ch.To, ch.Old)), icon("to", false), h.Text(fmt.Sprintf(" %d", ch.New)))
	case "new":
		return h.Text(i18n.Tf(l, "coach.new", ch.To))
	case "rename":
		return h.Text(i18n.Tf(l, "coach.renamed", ch.To))
	case "rounds":
		return h.Frag(h.Span(h.Class("muted"), h.Text(i18n.T(l, "settings.rounds")+": ")), h.Text(strconv.Itoa(ch.Old)+" "), icon("to", false), h.Text(" "+strconv.Itoa(ch.New)))
	case "level":
		return h.Frag(h.Span(h.Class("muted"), h.Text(i18n.T(l, "settings.difficulty")+": ")), h.Text(levelLabel(l, ch.Old)+" "), icon("to", false), h.Text(" "+levelLabel(l, ch.New)))
	default:
		return h.Frag(h.Span(h.Class("muted"), h.Text(i18n.T(l, "settings."+ch.Kind)+": ")), h.Text(i18n.Tf(l, "fmt.sec", ch.Old)+" "), icon("to", false), h.Text(" "+i18n.Tf(l, "fmt.sec", ch.New)))
	}
}

func (s *server) handleCoachAge(w http.ResponseWriter, r *http.Request, sess auth.Session) {
	_ = r.ParseForm()
	cfg := coach.FromEnv()
	if coachEligibility(sess.UserID, cfg) != app.WorkoutNeedsAge {
		redirect(w, r, "/coach")
		return
	}
	age := atoi(r.FormValue("age"))
	if age < 3 || age > 110 {
		redirect(w, r, "/coach?err=coach.age_invalid")
		return
	}
	if err := app.DB.SetMissingBirthYear(sess.UserID, time.Now().Year()-age); err != nil {
		log.Printf("coach age: %v", err)
		redirect(w, r, "/coach?err=settings.save_failed")
		return
	}
	redirect(w, r, "/coach")
}

func (s *server) handleCoachConsent(w http.ResponseWriter, r *http.Request, sess auth.Session) {
	cfg := coach.FromEnv()
	if recipients := cfg.Recipients(); recipients != "" {
		if err := app.DB.SetCoachConsent(sess.UserID, recipients); err != nil {
			log.Printf("coach consent %d: %v", sess.UserID, err)
		}
	}
	redirect(w, r, "/coach")
}

func (s *server) handleCoachAsk(w http.ResponseWriter, r *http.Request, sess auth.Session) {
	_ = r.ParseForm()
	cfg := coach.FromEnv()
	if coachEligibility(sess.UserID, cfg) != app.WorkoutEligible {
		redirect(w, r, "/coach")
		return
	}
	recipients := cfg.Recipients()
	if recipients == "" || app.DB.CoachConsent(sess.UserID) != recipients {
		redirect(w, r, "/coach")
		return
	}
	text := strings.TrimSpace(r.FormValue("text"))
	if runes := []rune(text); len(runes) > coachMaxText {
		text = string(runes[:coachMaxText])
	}
	if text == "" {
		redirect(w, r, "/coach")
		return
	}
	if coach.LimitReached(sess.UserID) {
		s.renderCoachScreen(w, r, sess, "coach.limit")
		return
	}

	uid, lang := sess.UserID, sess.Lang
	before := coachProgramID(uid)
	history, _ := app.DB.CoachRecent(uid, before, time.Now().Add(-coachMemory), 10)
	askCtx, cancel := context.WithTimeout(r.Context(), 2*time.Minute)
	res, snap, err := coach.Ask(askCtx, cfg, uid, lang, history, text)
	cancel()
	if err != nil {
		log.Printf("coach %d: %v", uid, err)
		s.renderCoachScreen(w, r, sess, "coach.error")
		return
	}

	program := coachProgramID(uid)
	reply := res.Reply
	if reply == "" {
		reply = i18n.T(i18n.Lang(lang), "coach.done")
	}
	changes, undo := "", ""
	if len(res.Changes) > 0 {
		b, _ := json.Marshal(res.Changes)
		changes, undo = string(b), coach.SnapshotJSON(snap)
	}
	if _, err := app.DB.AddCoachMessage(uid, db.CoachMessage{ProgramID: program, Role: "user", Text: text}); err != nil {
		log.Printf("coach save %d: %v", uid, err)
	}
	if _, err := app.DB.AddCoachMessage(uid, db.CoachMessage{ProgramID: program, Role: "coach", Text: reply, Changes: changes, Undo: undo}); err != nil {
		log.Printf("coach save %d: %v", uid, err)
	}
	if err := app.DB.PruneCoach(uid, program, coachKeep); err != nil {
		log.Printf("coach prune %d: %v", uid, err)
	}
	if isSwap(r) {
		s.renderCoachScreen(w, r, sess, "")
		return
	}
	redirect(w, r, "/coach")
}

func (s *server) handleCoachUndo(w http.ResponseWriter, r *http.Request, sess auth.Session) {
	_ = r.ParseForm()
	id, err := strconv.ParseInt(r.FormValue("id"), 10, 64)
	errKey := ""
	if err == nil && id > 0 {
		m, err := app.DB.CoachMessage(sess.UserID, id)
		if err == nil && !m.Undone && m.Undo != "" {
			if err = coach.Undo(sess.UserID, m.Undo); err == nil {
				err = app.DB.MarkCoachUndone(sess.UserID, id)
			}
		}
		if err != nil {
			log.Printf("coach undo %d: %v", sess.UserID, err)
			errKey = "coach.error"
		}
	}
	if errKey != "" {
		redirect(w, r, "/coach?err="+errKey)
		return
	}
	redirect(w, r, "/coach")
}

func (s *server) handleCoachReport(w http.ResponseWriter, r *http.Request, sess auth.Session) {
	_ = r.ParseForm()
	id, err := strconv.ParseInt(r.FormValue("id"), 10, 64)
	if err == nil && id > 0 {
		if err := app.DB.ReportCoachReply(sess.UserID, id); err != nil {
			log.Printf("coach report %d: %v", id, err)
			redirect(w, r, "/coach?err=coach.report_error")
			return
		}
	}
	redirect(w, r, "/coach")
}

// ---- Parent Coach (child profiles & kids30) ----

func parentExerciseLabel(l i18n.Lang, item coach.ParentItem) string {
	return item.Name + " · " + doseLabel(l, string(item.Unit), item.Value, item.PerSide)
}

func parentCoachViewNode(r *http.Request, sess auth.Session, l i18n.Lang, cfg coach.Config) h.Node {
	v := buildParentCoachState(r, sess.UserID, l)
	if !v.Open {
		return h.Div(
			h.Class("coach-permission"),
			h.P(h.Text(i18n.T(l, "coach.parent_intro"))),
			h.A(h.Class("btn primary"), h.Href("/coach?parent=1"), h.Data("swap", "replace"), h.Text(i18n.T(l, "coach.parent_open"))),
		)
	}
	if v.Workout == nil {
		return h.Div(
			h.Class("coach-permission"),
			h.P(h.Text(i18n.T(l, v.Message))),
			h.A(h.Class("courses-link"), h.Href("/programs?from=kids"), h.Data("swap", "push"), h.Text(i18n.T(l, "cat.kids"))),
		)
	}

	var inner h.Node
	if v.Index == -1 {
		btns := make([]h.Node, 0, len(v.Workout.Items)+1)
		btns = append(btns, h.P(h.Text(i18n.T(l, "coach.parent_exercise"))))
		for i, item := range v.Workout.Items {
			btns = append(btns, h.A(
				h.Class("btn"),
				h.Href(fmt.Sprintf("/coach?parent=1&idx=%d", i)),
				h.Data("swap", "replace"),
				h.Text(parentExerciseLabel(l, item)),
			))
		}
		inner = h.Frag(btns...)
	} else {
		item := v.Workout.Items[v.Index]
		if v.Preview != nil && v.Token != "" {
			inner = h.Frag(
				h.P(h.Text(parentExerciseLabel(l, v.Preview.From)+" "), icon("to", false), h.Text(" "+parentExerciseLabel(l, v.Preview.To))),
				h.Form(
					h.Method("post"),
					h.Action("/coach/parent"),
					h.Data("swap", "replace"),
					h.Style("display:contents"),
					h.Input(h.Type("hidden"), h.Name("action"), h.Value("apply")),
					h.Input(h.Type("hidden"), h.Name("token"), h.Value(v.Token)),
					h.Button(h.Class("btn primary"), h.Type("submit"), h.Text(i18n.T(l, "coach.parent_apply"))),
				),
				h.A(h.Class("btn"), h.Href("/coach?parent=1"), h.Data("swap", "replace"), h.Text(i18n.T(l, "settings.cancel"))),
			)
		} else {
			suggestForm := func(goal coach.ParentGoal, labelKey string) h.Node {
				return h.Form(
					h.Method("post"),
					h.Action("/coach/parent"),
					h.Data("swap", "replace"),
					h.Style("display:contents"),
					h.Input(h.Type("hidden"), h.Name("action"), h.Value("suggest")),
					h.Input(h.Type("hidden"), h.Name("idx"), h.Value(strconv.Itoa(v.Index))),
					h.Input(h.Type("hidden"), h.Name("goal"), h.Value(string(goal))),
					h.Button(h.Class("btn"), h.Type("submit"), h.Text(i18n.T(l, labelKey))),
				)
			}
			inner = h.Frag(
				h.P(h.Strong(h.Text(parentExerciseLabel(l, item)))),
				h.If(item.CanReduce, h.Frag(
					h.P(h.Text(i18n.T(l, "coach.parent_local"))),
					suggestForm(coach.ParentReduce, "coach.parent_less"),
				)),
				h.If(item.CanLighten || item.CanAvoidJumps, h.Frag(
					h.If(cfg.Enabled(), h.P(h.Text(i18n.Tf(l, "coach.parent_ai", cfg.Recipients())))),
					h.If(item.CanLighten, suggestForm(coach.ParentLighter, "coach.parent_easier")),
					h.If(item.CanAvoidJumps, suggestForm(coach.ParentNoJumps, "coach.parent_no_jumps")),
				)),
				h.If(!item.CanReduce && !item.CanLighten && !item.CanAvoidJumps, h.P(h.Text(i18n.T(l, "coach.parent_empty")))),
				h.A(h.Class("btn"), h.Href("/coach?parent=1"), h.Data("swap", "replace"), h.Text(i18n.T(l, "settings.cancel"))),
			)
		}
	}

	return h.Div(
		h.Class("coach-permission"),
		h.H2(h.Text(i18n.Tf(l, "fmt.day", v.Workout.Day)+" · "+i18n.T(l, "workout.main"))),
		h.If(v.Message != "", h.P(h.Role("status"), h.Text(i18n.T(l, v.Message)))),
		inner,
	)
}

func (s *server) handleCoachParent(w http.ResponseWriter, r *http.Request, sess auth.Session) {
	_ = r.ParseForm()
	cfg := coach.FromEnv()
	l := i18n.Lang(sess.Lang)
	if !coach.ParentContext(coachEligibility(sess.UserID, cfg)) {
		redirect(w, r, "/coach")
		return
	}

	switch r.FormValue("action") {
	case "suggest":
		idx, err := strconv.Atoi(r.FormValue("idx"))
		goal := coach.ParentGoal(r.FormValue("goal"))
		pw, wErr := coach.LoadParentWorkout(sess.UserID, l)
		if err != nil || wErr != nil || pw == nil {
			redirect(w, r, "/coach?parent=1&msg=coach.error")
			return
		}
		proposal, sErr := pw.Suggest(r.Context(), cfg, sess.UserID, l, idx, goal)
		switch sErr {
		case nil:
			tok := storeParentProposal(sess.UserID, idx, proposal)
			redirect(w, r, fmt.Sprintf("/coach?parent=1&idx=%d&proposal=%s", idx, tok))
		case coach.ErrParentChanged:
			redirect(w, r, "/coach?parent=1&msg=coach.parent_changed")
		case coach.ErrParentOption:
			redirect(w, r, fmt.Sprintf("/coach?parent=1&idx=%d&msg=coach.parent_empty", idx))
		default:
			redirect(w, r, fmt.Sprintf("/coach?parent=1&idx=%d&msg=coach.error", idx))
		}
	case "apply":
		sp, ok := loadParentProposal(sess.UserID, r.FormValue("token"), true)
		if !ok || sp.proposal == nil {
			redirect(w, r, "/coach?parent=1&msg=coach.parent_changed")
			return
		}
		err := sp.proposal.Apply(sess.UserID)
		switch err {
		case nil:
			redirect(w, r, "/coach?parent=1&msg=coach.parent_saved")
		case coach.ErrParentChanged:
			redirect(w, r, "/coach?parent=1&msg=coach.parent_changed")
		default:
			redirect(w, r, "/coach?parent=1&msg=settings.save_failed")
		}
	default:
		redirect(w, r, "/coach?parent=1")
	}
}
