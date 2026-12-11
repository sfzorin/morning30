package pages

import (
	"fmt"
	"log"
	"math"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"

	"morning30/assets"
	"morning30/internal/app"
	"morning30/internal/auth"
	"morning30/internal/fitness"
	h "morning30/internal/htmlx"
	"morning30/internal/i18n"
	"morning30/path"
)

// fitScore is what settings show of the last test: the index on its scale
// for a complete assessment, or the number of measurements.
type fitScore struct {
	Text     string
	Index    int
	HasIndex bool
}

func fitnessSummary(l i18n.Lang, userID int64) fitScore {
	latest, _, ok, _ := app.LatestFitness(userID)
	switch {
	case !ok:
		return fitScore{}
	case !latest.HasIndex:
		return fitScore{Text: i18n.Tf(l, "fitness.completed", latest.Results.Count())}
	}
	return fitScore{Index: latest.Index, HasIndex: true}
}

var indexBorders = []int{35, 55, 75}

func indexBar(index int) zoneBar {
	z := zoneBar{Shares: []int{35, 20, 20, 25}, Colors: resultColor, Value: strconv.Itoa(index)}
	lo, hi := 0, 100
	for i, b := range indexBorders {
		if index >= b {
			z.Zone, lo = i+1, b
		} else if hi == 100 {
			hi = b
		}
		z.Borders = append(z.Borders, strconv.Itoa(b))
	}
	z.Within = float64(index-lo) / float64(hi-lo)
	return z
}

func numberValue(v int) string {
	if v <= 0 {
		return ""
	}
	return strconv.Itoa(v)
}

func atoi(s string) int {
	n, _ := strconv.Atoi(strings.TrimSpace(s))
	return n
}

var profileConcerns = []struct{ Key, Label string }{
	{fitness.Back, "fitness.c_back"}, {fitness.Knees, "fitness.c_knees"},
	{fitness.Pressure, "fitness.c_pressure"}, {fitness.Feet, "fitness.c_feet"},
}

// profileFormView renders "About you" inside settings. Controls autosave via
// POST /settings/profile and refresh #assessment + #profile-err without
// resetting focus inside the profile inputs.
func profileFormView(sess auth.Session, errKey string) h.Node {
	l := i18n.Lang(sess.Lang)
	p, _ := app.FitnessProfile(sess.UserID)
	year := time.Now().Year()

	return h.Form(
		h.Class("fit-form"),
		h.Method("post"),
		h.Action("/settings/profile"),
		h.Data("autosave", "#assessment,#profile-err"),
		h.Novalidate(true),
		h.Div(
			h.Class("fit-nums"),
			h.El("fieldset",
				h.Class("fit-born"),
				h.El("legend", h.Class("fit-label"), h.Text(i18n.T(l, "fitness.birth"))),
				h.Div(
					h.Input(
						h.Class("text-input"),
						h.Name("birth_year"),
						h.Type("number"),
						h.Attr("inputmode", "numeric"),
						h.Attr("autocomplete", "bday-year"),
						h.AttrInt("min", year-fitness.MaxAge),
						h.AttrInt("max", year-fitness.MinAge),
						h.Value(numberValue(p.BirthYear)),
						h.AriaLabel(i18n.T(l, "fitness.birth_year")),
					),
					h.Input(
						h.Class("text-input"),
						h.Name("birth_month"),
						h.Type("number"),
						h.Attr("inputmode", "numeric"),
						h.Attr("autocomplete", "bday-month"),
						h.Attr("min", "1"),
						h.Attr("max", "12"),
						h.Value(numberValue(p.BirthMonth)),
						h.AriaLabel(i18n.T(l, "fitness.birth_month")),
					),
				),
			),
			h.Label(
				h.Span(h.Class("fit-label"), h.Text(i18n.T(l, "fitness.height"))),
				h.Input(
					h.Class("text-input"),
					h.Name("height"),
					h.Type("number"),
					h.Attr("inputmode", "numeric"),
					h.Attr("min", "80"),
					h.Attr("max", "250"),
					h.Value(numberValue(p.Height)),
				),
			),
			h.Label(
				h.Span(h.Class("fit-label"), h.Text(i18n.T(l, "fitness.weight"))),
				h.Input(
					h.Class("text-input"),
					h.Name("weight"),
					h.Type("number"),
					h.Attr("inputmode", "numeric"),
					h.Attr("min", "15"),
					h.Attr("max", "300"),
					h.Value(numberValue(p.Weight)),
				),
			),
		),
		h.Div(
			h.Class("figure-grid"),
			h.Role("radiogroup"),
			h.AriaLabel(i18n.T(l, "settings.sex")),
			h.Map(app.Figures, func(figure string) h.Node {
				return h.Label(
					h.Class("figure-option"),
					h.Input(
						h.Class("figure-radio"),
						h.Type("radio"),
						h.Name("figure"),
						h.Value(figure),
						h.Checked(p.Sex == figure),
					),
					h.Span(h.Class("figure-choice"), figureTile(l, figure)),
				)
			}),
		),
		h.El("fieldset",
			h.El("legend", h.Class("fit-label"), h.Text(i18n.T(l, "fitness.concerns"))),
			h.Div(
				h.Class("chips"),
				h.Map(profileConcerns, func(c struct{ Key, Label string }) h.Node {
					return h.Label(
						h.Class("fit-chip"),
						h.Input(
							h.Type("checkbox"),
							h.Name("c_"+c.Key),
							h.Value("1"),
							h.Checked(p.Has(c.Key)),
						),
						h.Span(h.Text(i18n.T(l, c.Label))),
					)
				}),
			),
		),
		profileErrorNode(l, errKey),
	)
}

func profileErrorNode(l i18n.Lang, errKey string) h.Node {
	if errKey == "" {
		return h.Div(h.ID("profile-err"))
	}
	return h.Div(
		h.ID("profile-err"),
		h.P(h.Class("err"), h.Role("alert"), h.Text(i18n.T(l, errKey))),
	)
}

func parseBoundedNumber(raw string, lo, hi int) (int, bool) {
	if strings.TrimSpace(raw) == "" {
		return 0, true
	}
	v, err := strconv.Atoi(strings.TrimSpace(raw))
	return v, err == nil && v >= lo && v <= hi
}

// saveProfileChange applies one changed control of the profile form to the stored
// profile. A value outside its range is reported as an i18n error key and leaves
// the stored profile unchanged.
func saveProfileChange(userID int64, name, value string, checked bool) string {
	p, _ := app.FitnessProfile(userID)
	ok, problem := true, "settings.save_failed"
	switch name {
	case "birth_year":
		year := time.Now().Year()
		p.BirthYear, ok = parseBoundedNumber(value, year-fitness.MaxAge, year-fitness.MinAge)
		problem = "fitness.birth_invalid"
	case "birth_month":
		p.BirthMonth, ok = parseBoundedNumber(value, 1, 12)
		problem = "fitness.birth_invalid"
	case "height":
		p.Height, ok = parseBoundedNumber(value, 80, 250)
	case "weight":
		p.Weight, ok = parseBoundedNumber(value, 15, 300)
	case "figure":
		if ok = slices.Contains(app.Figures, value); ok {
			p.Sex = value
		}
	default:
		key := strings.TrimPrefix(name, "c_")
		if ok = key != name && slices.Contains(fitness.Concerns, key); ok {
			p.Concerns = slices.DeleteFunc(p.Concerns, func(c string) bool { return c == key })
			if checked {
				p.Concerns = append(p.Concerns, key)
			}
		}
	}
	p.Child = p.Sex == "b" || p.Sex == "g"
	if !ok {
		return problem
	}
	if err := app.SaveFitnessProfile(userID, p); err != nil {
		log.Printf("profile save %d: %v", userID, err)
		return problem
	}
	return ""
}

// saveProfileForm validates and saves a submitted profile form atomically.
func saveProfileForm(userID int64, form url.Values) string {
	p, _ := app.FitnessProfile(userID)
	year := time.Now().Year()

	by, ok := parseBoundedNumber(form.Get("birth_year"), year-fitness.MaxAge, year-fitness.MinAge)
	if !ok {
		return "fitness.birth_invalid"
	}
	bm, ok := parseBoundedNumber(form.Get("birth_month"), 1, 12)
	if !ok {
		return "fitness.birth_invalid"
	}
	ht, ok := parseBoundedNumber(form.Get("height"), 80, 250)
	if !ok {
		return "settings.save_failed"
	}
	wt, ok := parseBoundedNumber(form.Get("weight"), 15, 300)
	if !ok {
		return "settings.save_failed"
	}
	if fig := form.Get("figure"); fig != "" {
		if !slices.Contains(app.Figures, fig) {
			return "settings.save_failed"
		}
		p.Sex = fig
	}
	var concerns []string
	for _, c := range profileConcerns {
		if form.Get("c_"+c.Key) != "" {
			concerns = append(concerns, c.Key)
		}
	}
	p.BirthYear = by
	p.BirthMonth = bm
	p.Height = ht
	p.Weight = wt
	p.Concerns = concerns
	p.Child = p.Sex == "b" || p.Sex == "g"

	if err := app.SaveFitnessProfile(userID, p); err != nil {
		log.Printf("profile save %d: %v", userID, err)
		return "settings.save_failed"
	}
	return ""
}

// testStep is one exercise of the self-test as the page script sees it.
type testStep struct {
	ID      string   `json:"id"`   // push | squat (chair stands) | plank | pull
	Kind    string   `json:"kind"` // count | timed | hold
	Max     int      `json:"max"`
	Seconds int      `json:"seconds,omitempty"`
	Name    string   `json:"name"`
	Hint    string   `json:"hint"`
	Frames  []string `json:"frames"`
}

type testPayload struct {
	BCP47        string            `json:"bcp47"`
	Voice        bool              `json:"voice"`
	FromSettings bool              `json:"fromSettings"`
	Steps        []testStep        `json:"steps"`
	Labels       map[string]string `json:"labels"`
}

type testPage struct {
	sess         auth.Session
	fromSettings bool
}

func (t testPage) payload() testPayload {
	l := i18n.Lang(t.sess.Lang)
	cat := app.UserCatalog(t.sess.UserID)
	sex := app.DB.GetSex(t.sess.UserID)
	step := func(id, kind, exercise, hint string, max int) testStep {
		return testStep{ID: id, Kind: kind, Max: max, Name: cat.Name(l, exercise), Hint: i18n.T(l, hint), Frames: app.ExerciseFrames(cat, exercise, sex)}
	}
	chair := step("squat", "timed", "L10", "fitness.squat_hint", fitness.MaxSquats)
	chair.Name, chair.Seconds = i18n.T(l, "fitness.r_squat"), fitness.ChairSeconds
	return testPayload{
		BCP47:        i18n.BCP47(l),
		Voice:        t.sess.VoiceMode != "off",
		FromSettings: t.fromSettings,
		Steps: []testStep{
			step("push", "count", "P01", "fitness.push_hint", fitness.MaxPushUps),
			chair,
			step("plank", "hold", "C01", "fitness.plank_hint", fitness.MaxPlankSec),
			step("pull", "count", "PU06", "fitness.pull_hint", fitness.MaxPullUps),
		},
		Labels: map[string]string{
			"start":   i18n.T(l, "fitness.start_timer"),
			"stop":    i18n.T(l, "fitness.stop"),
			"reps":    i18n.Cue(l, "reps"),
			"seconds": i18n.Cue(l, "seconds"),
			"go":      i18n.Cue(l, "go"),
			"error":   i18n.T(l, "fitness.save_failed"),
		},
	}
}

func (t testPage) view() (string, h.Node) {
	l := i18n.Lang(t.sess.Lang)
	back, backLabel := "/", "nav.home"
	if t.fromSettings {
		back, backLabel = path.AssessmentSettingsURL, "nav.settings"
	}
	node := h.Div(
		h.Class("player fit-test"),
		h.Div(
			h.Class("player-top"),
			h.A(h.Href(back), h.Class("quit"), h.AriaLabel(i18n.T(l, backLabel)), icon("back", false)),
			h.Div(h.Class("phase"), h.Text(i18n.T(l, "fitness.test"))),
			h.Div(h.Class("pbar fit-bar")),
		),
		h.Div(
			h.Class("stage"),
			h.Div(h.Class("ex-visual"), h.Img(h.Class("ex-svg"), h.Attr("alt", ""))),
			h.Div(h.Class("ex-name")),
			h.P(h.Class("fit-hint")),
			h.Div(
				h.Class("fit-count"),
				h.Button(h.Class("lvl-btn fit-minus"), h.Type("button"), h.AriaLabel("−"), icon("minus", false)),
				h.Label(
					h.Class("fit-entry"),
					h.Input(h.Class("fit-value"), h.Type("number"), h.Attr("inputmode", "numeric"), h.Attr("enterkeyhint", "done"), h.Attr("min", "0"), h.Attr("step", "1"), h.Required(true), h.Placeholder("—")),
					h.Span(h.Class("fit-unit")),
				),
				h.Button(h.Class("lvl-btn fit-plus"), h.Type("button"), h.AriaLabel("+"), icon("plus", false)),
			),
			h.Div(h.Class("fit-clock hidden"), h.Role("timer")),
			h.P(h.Class("err fit-err hidden"), h.Role("alert")),
		),
		h.Div(
			h.Class("done-row"),
			h.Button(h.Class("btn fit-timer hidden"), h.Type("button")),
			h.Button(h.Class("btn primary fit-main"), h.Type("button"), h.Text(i18n.T(l, "workout.done"))),
		),
		h.Div(
			h.Class("controls"),
			h.Button(h.Class("btn fit-back"), h.Type("button"), h.Text(i18n.T(l, "workout.prev"))),
			h.Button(h.Class("btn fit-skip-step"), h.Type("button"), h.Text(i18n.T(l, "workout.skip"))),
		),
		h.DataScript("payload", t.payload()),
		h.InlineScript(assets.FitnessTest),
	)
	return i18n.T(l, "fitness.test"), node
}

type fitnessPage struct {
	sess         auth.Session
	fromSettings bool
}

func clock(sec int) string {
	return fmt.Sprintf("%d:%02d", sec/60, sec%60)
}

var zoneShare = []int{12, 14, 34, 20, 20}
var zoneColor = []string{"red", "yellow", "green", "yellow", "red"}

var (
	resultShare = []int{18, 20, 34, 28}
	resultColor = []string{"red", "yellow", "green", "high"}
)

type zoneBar struct {
	Shares  []int
	Colors  []string
	Zone    int
	Within  float64
	Value   string
	Borders []string
}

func (z zoneBar) at(zone int, within float64) float64 {
	start := 0
	for _, share := range z.Shares[:zone] {
		start += share
	}
	return float64(start) + math.Max(0.06, math.Min(0.94, within))*float64(z.Shares[zone])
}

func percent(v float64) string {
	return strconv.FormatFloat(v, 'f', 1, 64) + "%"
}

func zoneScale(z zoneBar) h.Node {
	at := z.at(z.Zone, z.Within)
	pos := "--at:" + percent(at)

	zones := make([]h.Node, 0, len(z.Shares)+1)
	for i, share := range z.Shares {
		cls := "fit-zone " + z.Colors[i]
		if i == z.Zone {
			cls += " on"
		}
		zones = append(zones, h.El("i", h.Class(cls), h.Style("flex:"+strconv.Itoa(share))))
	}
	zones = append(zones, h.B(h.Class("fit-zone-mark")))

	border := 0
	var borders []h.Node
	for i, text := range z.Borders {
		border += z.Shares[i]
		if i == len(z.Borders)-1 || text != z.Borders[i+1] {
			borders = append(borders, h.Span(h.Style("--at:"+strconv.Itoa(border)+"%"), h.Text(text)))
		}
	}

	return h.Div(
		h.Class("fit-scale"),
		h.Div(h.Class("fit-val"), h.B(h.Class("c-"+z.Colors[z.Zone]), h.Style(pos), h.Text(z.Value))),
		h.Div(append([]h.Node{h.Class("fit-zones"), h.Style(pos), h.AriaHidden("true")}, zones...)...),
		h.Div(append([]h.Node{h.Class("fit-zone-kg"), h.AriaHidden("true")}, borders...)...),
	)
}

func weightBar(l i18n.Lang, w fitness.Weight) zoneBar {
	z := zoneBar{Shares: zoneShare, Colors: zoneColor, Zone: w.Zone - fitness.ZoneRedLow, Within: w.Within,
		Value: i18n.Tf(l, "fmt.kg", w.Kg)}
	for i, kg := range w.Bounds {
		text := strconv.Itoa(kg)
		if i == len(w.Bounds)-1 {
			text = i18n.Tf(l, "fmt.kg", kg)
		}
		z.Borders = append(z.Borders, text)
	}
	return z
}

func resultBar(sc fitness.Scale, seconds bool) zoneBar {
	z := zoneBar{Shares: resultShare, Colors: resultColor, Zone: sc.Zone, Within: sc.Within,
		Value: resultValue(sc.Value, seconds)}
	for _, b := range sc.Bounds {
		z.Borders = append(z.Borders, resultValue(b, seconds))
	}
	return z
}

func resultValue(v int, seconds bool) string {
	if v < 0 {
		return "—"
	}
	if seconds {
		return clock(v)
	}
	return strconv.Itoa(v)
}

func (f fitnessPage) view() (string, h.Node) {
	l := i18n.Lang(f.sess.Lang)
	back, backLabel, testHref := "/", "nav.home", "/test"
	if f.fromSettings {
		back, backLabel, testHref = path.AssessmentSettingsURL, "nav.settings", "/test?from=settings"
	}
	latest, previous, has, hasPrev := app.LatestFitness(f.sess.UserID)
	profile, _ := app.FitnessProfile(f.sess.UserID)
	weight, hasWeight := profile.WeightScale()
	scales, measured := profile.Scales(latest.Results)
	rows := []struct {
		Key     string
		Value   int
		Seconds bool
	}{
		{"fitness.r_push", latest.Results.PushUps, false}, {"fitness.r_squat", latest.Results.Squats, false},
		{"fitness.r_plank", latest.Results.PlankSec, true}, {"fitness.r_pull", latest.Results.PullUps, false},
	}
	history := app.History(f.sess.UserID)
	indexChart := historyChart(l, history.Index, indexBands, strconv.Itoa)
	var charts [4]chart
	for i, r := range rows {
		if measured[i] {
			charts[i] = historyChart(l, history.Results[i], resultBands(scales[i].Bounds), func(v int) string { return resultValue(v, r.Seconds) })
		}
	}
	var weightChart chart
	if hasWeight {
		weightChart = historyChart(l, history.Weight, weightBands(weight.Bounds), func(v int) string { return i18n.Tf(l, "fmt.kg", v) })
	}

	var resultNodes h.Node
	if has {
		var top h.Node
		if latest.HasIndex {
			aria := i18n.T(l, "fitness.index_name") + " · " + strconv.Itoa(latest.Index) + " " + i18n.T(l, "fitness.of100")
			if indexChart.ok() {
				top = h.Details(
					h.Class("settings-card fit-total fit-hist"),
					h.Summary(
						h.AriaLabel(aria),
						h.Div(h.Class("fit-total-head"), h.H2(h.Text(i18n.T(l, "fitness.index_name"))), icon("expand", false)),
						zoneScale(indexBar(latest.Index)),
					),
					chartSVG(indexChart),
				)
			} else {
				top = h.Div(
					h.Class("settings-card fit-total"),
					h.AriaLabel(aria),
					h.H2(h.Text(i18n.T(l, "fitness.index_name"))),
					zoneScale(indexBar(latest.Index)),
				)
			}
		} else {
			top = h.Frag(
				h.P(h.Class("fit-level"), h.Text(i18n.Tf(l, "fitness.completed", latest.Results.Count()))),
				h.P(h.Text(i18n.T(l, "fitness.index_requirements"))),
				h.If(hasPrev, h.P(h.Text(i18n.Tf(l, "fitness.last_index", previous.Index)))),
				h.If(latest.Results.Count() == 4, h.A(h.Class("btn"), h.Href(path.ProfileSettingsURL), h.Text(i18n.T(l, "fitness.set_age")))),
			)
		}

		rowNodes := make([]h.Node, 0, len(rows)+1)
		for i, r := range rows {
			if measured[i] {
				rowNodes = append(rowNodes, histRow(i18n.T(l, r.Key), resultBar(scales[i], r.Seconds), charts[i]))
			} else {
				rowNodes = append(rowNodes, h.Div(
					h.Class("srow"),
					h.Span(h.Text(i18n.T(l, r.Key))),
					h.Span(h.Class("fit-res"), h.Text(resultValue(r.Value, r.Seconds))),
				))
			}
		}
		if hasWeight {
			rowNodes = append(rowNodes, histRow(i18n.T(l, "fitness.weight_row"), weightBar(l, weight), weightChart))
		} else if latest.HasIndex {
			rowNodes = append(rowNodes, h.Div(
				h.Class("srow"),
				h.Span(h.Text(i18n.T(l, "fitness.weight_row"))),
				h.A(h.Class("fit-score-link"), h.Href(path.ProfileSettingsURL), h.Text(i18n.T(l, "fitness.set_body")), icon("next", false)),
			))
		}

		resultNodes = h.Frag(
			top,
			h.Div(append([]h.Node{h.Class("settings-card")}, rowNodes...)...),
		)
	}

	node := h.Main(
		h.Class("screen"),
		h.Section(
			h.Class("fit result"),
			h.Div(
				h.Class("lib-head"),
				h.A(h.Href(back), h.Class("lib-back"), h.AriaLabel(i18n.T(l, backLabel)), icon("back", false)),
				h.H1(h.Text(i18n.T(l, "fitness.title"))),
			),
			resultNodes,
			h.A(h.Class("btn fit-go"), h.Href(testHref), h.Text(i18n.T(l, "fitness.retest"))),
		),
	)
	return i18n.T(l, "fitness.title"), node
}

func histRow(label string, bar zoneBar, c chart) h.Node {
	if c.ok() {
		return h.Details(
			h.Class("fit-hist"),
			h.Summary(
				h.Class("srow fit-line"),
				h.Span(h.Text(label)),
				zoneScale(bar),
				icon("expand", false),
			),
			chartSVG(c),
		)
	}
	return h.Div(
		h.Class("srow fit-line"),
		h.Span(h.Text(label)),
		zoneScale(bar),
	)
}

func chartSVG(c chart) h.Node {
	var children []h.Node
	children = append(children,
		h.Class("fit-chart"),
		h.Attr("viewBox", "0 0 "+num(chartW)+" "+num(chartH)),
		h.AriaHidden("true"),
	)
	for _, b := range c.Bands {
		children = append(children, h.El("rect",
			h.Class("band "+b.Color),
			h.Attr("x", "0"),
			h.Attr("y", b.Y),
			h.Attr("width", num(chartW)),
			h.Attr("height", b.H),
		))
	}
	children = append(children, h.El("polyline", h.Class("fit-chart-line"), h.Attr("points", c.Line)))
	for _, p := range c.Points {
		cls, r := "pt", "4"
		if p.Last {
			cls, r = "pt last", "6"
		}
		children = append(children, h.El("circle",
			h.Class(cls),
			h.Attr("cx", p.X),
			h.Attr("cy", p.Y),
			h.Attr("r", r),
		))
		if p.ShowValue {
			children = append(children, h.El("text",
				h.Class("val c-"+p.Color),
				h.Attr("x", p.X),
				h.Attr("y", p.Y),
				h.Attr("dy", p.ValueDy),
				h.Attr("text-anchor", p.Anchor),
				h.Text(p.Value),
			))
		}
		if p.ShowDate {
			children = append(children, h.El("text",
				h.Class("date"),
				h.Attr("x", p.X),
				h.Attr("y", num(chartH-6)),
				h.Attr("text-anchor", p.Anchor),
				h.Text(p.Date),
			))
		}
	}
	return h.Svg(children...)
}

func (s *server) handleTestGet(w http.ResponseWriter, r *http.Request, sess auth.Session) {
	fromSettings := r.URL.Query().Get("from") == "settings"
	title, body := (testPage{sess: sess, fromSettings: fromSettings}).view()
	s.renderDoc(w, sess, title, body)
}

func (s *server) handleFitnessGet(w http.ResponseWriter, r *http.Request, sess auth.Session) {
	fromSettings := r.URL.Query().Get("from") == "settings"
	title, body := (fitnessPage{sess: sess, fromSettings: fromSettings}).view()
	s.renderDoc(w, sess, title, body)
}
