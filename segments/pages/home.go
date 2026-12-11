package pages

import (
	"fmt"
	"net/http"
	"strconv"
	"time"

	"morning30/assets"
	"morning30/internal/app"
	"morning30/internal/auth"
	"morning30/internal/coach"
	"morning30/internal/content"
	h "morning30/internal/htmlx"
	"morning30/internal/i18n"
)

func (s *server) handleHomeGet(w http.ResponseWriter, r *http.Request, sess auth.Session) {
	off, _ := strconv.Atoi(r.URL.Query().Get("m"))
	calOpen := r.URL.Query().Has("m")

	l := i18n.Lang(sess.Lang)
	today := app.Today()
	pos := app.CurrentPosition(sess.UserID)
	streak, _ := app.DB.Streak(sess.UserID, today)
	doneToday, _ := app.DB.HasActivity(sess.UserID, today)

	cycle := pos/content.TotalDays + 1
	curDay := pos%content.TotalDays + 1
	wk := app.UserWorkout(sess.UserID, curDay)
	mainRounds := 1
	for _, item := range wk.Items {
		if item.Slot == content.Main && item.Round > mainRounds {
			mainRounds = item.Round
		}
	}

	startLabel := i18n.T(l, "home.start")
	if pos > 0 {
		startLabel = i18n.T(l, "home.continue")
	}
	if doneToday {
		startLabel = i18n.T(l, "home.repeat")
	}

	greeting := i18n.T(l, "home.morning")
	if sess.Name != "" {
		greeting += ", " + sess.Name
	}
	greeting += "!"

	testDue := app.CycleTestDue(sess.UserID, pos)
	resumeData := map[string]any{
		"userId":     sess.UserID,
		"position":   pos,
		"programKey": app.WorkoutProgramKey(sess.UserID),
		"streak":     streak,
		"restartAt":  app.CycleRestartAt(sess.UserID),
	}

	var heroBody h.Node
	if testDue {
		heroBody = h.Frag(
			h.Div(h.Class("day-num"), h.Text(i18n.T(l, "home.cycle_done"))),
			h.P(h.Class("day-meta"), h.Text(i18n.T(l, "home.cycle_test"))),
			h.A(h.Class("btn primary big"), h.Href("/test"), h.Text(i18n.T(l, "fitness.retest"))),
			h.A(h.Class("btn big start-workout"), h.Href("/start"), h.Text(i18n.Tf(l, "home.start_cycle", cycle))),
			h.A(h.Class("btn big resume-workout hidden"), h.Href("/"), h.Text(i18n.T(l, "home.continue"))),
		)
	} else {
		lv := app.DB.GetLevel(sess.UserID)
		heroBody = h.Frag(
			h.Div(h.Class("day-num"), h.Text(i18n.Tf(l, "fmt.day", curDay))),
			h.Div(
				h.Class("day-meta"),
				h.Span(h.Text(fmt.Sprintf("%s: %d", i18n.T(l, "home.rounds"), mainRounds))),
				h.A(h.Class("day-count"), h.Href("/today"), h.Data("swap", "push"), h.Text(i18n.Tn(l, "fmt.exercises", len(wk.Items)))),
				h.Span(h.Text("≈ "+i18n.Tf(l, "fmt.min", minutes(wk.EstSec)))),
				h.If(!wk.FixedDifficulty && lv != 0, h.Span(h.Text(i18n.T(l, "home.level")+" "+levelLabel(l, lv)))),
			),
			h.A(h.Class("btn primary big start-workout"), h.Href("/start"), h.Text(startLabel)),
			h.A(h.Class("btn primary big resume-workout hidden"), h.Href("/"), h.Text(i18n.T(l, "home.continue"))),
		)
	}

	load := app.CycleLoad(sess.UserID)
	shown := make([]int, len(load))
	for i, sec := range load {
		shown[i] = minutes(sec)
	}
	light := content.LightDays(shown)
	cells := make([]h.Node, 0, content.TotalDays)
	for d := 1; d <= content.TotalDays; d++ {
		cells = append(cells, homeCycleCell(l, d, curDay, load[d-1], light[d]))
	}

	showCoach := coach.FromEnv().Enabled() || coach.ParentContext(app.WorkoutAccess(sess.UserID))

	body := h.Main(
		h.Class("screen"),
		topHeader(sess, greeting),
		h.If(sess.IsGuest, h.Div(
			h.Class("guest-note"),
			h.Span(h.Text(i18n.T(l, "guest.note"))),
			h.A(h.Class("btn primary small"), h.Href("/register"), h.Data("swap", "push"), h.Text(i18n.T(l, "auth.register"))),
		)),
		h.Section(
			h.Class("hero"),
			h.If(doneToday, h.P(h.Class("done-banner"), h.Text(i18n.T(l, "home.done_today")))),
			h.A(h.Class("hero-program"), h.Href("/program"), h.Data("swap", "push"), h.Text(app.ProgramTitle(sess.UserID, sess.Lang)+" "), icon("settings", false)),
			heroBody,
			h.P(
				h.Class("home-save-status hidden"),
				h.Role("status"),
				h.Data("pending", i18n.T(l, "done.save_pending")),
				h.Data("saved", i18n.T(l, "done.saved")),
			),
		),
		h.Details(
			h.Class("streak"),
			h.Open(calOpen),
			h.Summary(
				h.Class("streak-row"),
				h.AriaLabel(i18n.T(l, "home.calendar")),
				h.Span(h.Class("fire"), flameMark(30)),
				h.Span(h.Class("streak-n"), h.AriaLabel(fmt.Sprintf("%s %d", i18n.T(l, "home.streak"), streak)), h.Int(streak)),
				homeWeekView(sess.UserID, l, today),
			),
			h.Section(
				h.Class("calendar"),
				homeMonthView(sess.UserID, l, off),
			),
		),
		h.Section(
			h.Class("cycle"),
			h.H3(h.Text(i18n.Tf(l, "fmt.cycle", cycle))),
			h.Div(append([]h.Node{h.Class("cyc-grid")}, cells...)...),
			h.If(len(light) > 0, h.P(h.Class("cyc-legend"), h.El("i"), h.Text(i18n.T(l, "landing.light")))),
		),
		h.DataScript("resume", resumeData),
		h.InlineScript(assets.WorkoutHome()),
		h.If(showCoach, h.A(
			h.Class("coach-fab"),
			h.Href("/coach"),
			h.Data("swap", "push"),
			h.AriaLabel(i18n.T(l, "coach.title")),
			icon("sparkles", false),
		)),
	)
	s.renderDoc(w, sess, i18n.T(l, "app.name"), body)
}

func homeWeekView(userID int64, l i18n.Lang, todayStr string) h.Node {
	day, err := time.ParseInLocation("2006-01-02", todayStr, time.Local)
	if err != nil {
		day = time.Now()
	}
	monday := day.AddDate(0, 0, -((int(day.Weekday()) + 6) % 7))
	sunday := monday.AddDate(0, 0, 6)
	acts, _ := app.DB.ActivityInRange(userID, monday.Format("2006-01-02"), sunday.Format("2006-01-02"))

	days := make([]h.Node, 0, 8)
	days = append(days, h.Class("week"), h.AriaHidden("true"))
	for wd := 0; wd < 7; wd++ {
		date := monday.AddDate(0, 0, wd)
		ds := date.Format("2006-01-02")
		cls := "wk-day"
		if ds == todayStr {
			cls += " today"
		}
		if ds > todayStr {
			cls += " future"
		}
		days = append(days, h.Span(
			h.Class(cls),
			h.Small(h.Text(i18n.Weekday(l, wd))),
			h.B(h.IfElse(acts[ds], flameMark(14), h.Int(date.Day()))),
		))
	}
	return h.Span(days...)
}

func homeMonthView(userID int64, l i18n.Lang, off int) h.Node {
	now := time.Now()
	base := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.Local)
	disp := base.AddDate(0, off, 0)
	year := disp.Year()
	month := int(disp.Month())
	daysIn := time.Date(year, time.Month(month)+1, 0, 0, 0, 0, 0, time.Local).Day()
	lead := (int(disp.Weekday()) + 6) % 7
	first := disp.Format("2006-01-02")
	last := time.Date(year, time.Month(month), daysIn, 0, 0, 0, 0, time.Local).Format("2006-01-02")
	acts, _ := app.DB.ActivityInRange(userID, first, last)
	todayStr := app.Today()

	weekdays := make([]h.Node, 0, 8)
	weekdays = append(weekdays, h.Class("cal-week"))
	for wd := 0; wd < 7; wd++ {
		weekdays = append(weekdays, h.Span(h.Text(i18n.Weekday(l, wd))))
	}

	grid := make([]h.Node, 0, lead+daysIn+1)
	grid = append(grid, h.Class("cal-grid month"))
	for b := 0; b < lead; b++ {
		grid = append(grid, h.Div(h.Class("cal-blank")))
	}
	for dd := 1; dd <= daysIn; dd++ {
		ds := fmt.Sprintf("%04d-%02d-%02d", year, month, dd)
		cls := "cal-day"
		if acts[ds] {
			cls += " act"
		}
		if ds == todayStr {
			cls += " today"
		}
		if ds > todayStr {
			cls += " future"
		}
		grid = append(grid, h.Div(
			h.Class(cls),
			h.Div(
				h.Class("cal-in"),
				h.Span(h.Int(dd)),
				h.El("i", h.If(acts[ds], flameMark(12))),
			),
		))
	}

	prevHref := fmt.Sprintf("/?m=%d", off-1)
	nextHref := fmt.Sprintf("/?m=%d", off+1)
	return h.Frag(
		h.Div(
			h.Class("cal-head"),
			h.A(h.Class("cal-nav"), h.Href(prevHref), h.Data("swap", ".calendar"), h.Data("history", "none"), h.DataFlag("noscroll", true), icon("prev", false)),
			h.Span(h.Class("cal-title"), h.Text(fmt.Sprintf("%s %d", i18n.Month(l, month), year))),
			h.A(h.Class("cal-nav"), h.Href(nextHref), h.Data("swap", ".calendar"), h.Data("history", "none"), h.DataFlag("noscroll", true), icon("next", false)),
		),
		h.Div(weekdays...),
		h.Div(grid...),
	)
}

func homeCycleCell(l i18n.Lang, d, current, sec int, light bool) h.Node {
	done := d < current
	isCurrent := d == current
	locked := d > current
	cls := "cell"
	if done {
		cls += " done"
	}
	if isCurrent {
		cls += " current"
	}
	if locked {
		cls += " locked"
	}
	if light && !done {
		cls += " light"
	}
	return h.A(
		h.Class(cls),
		h.Href(fmt.Sprintf("/day/%d", d)),
		h.Int(d),
		h.Small(h.Text(i18n.Tf(l, "fmt.min", minutes(sec)))),
	)
}
