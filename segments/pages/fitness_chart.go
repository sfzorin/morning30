package pages

import (
	"math"
	"strconv"
	"strings"
	"time"

	"morning30/internal/app"
	"morning30/internal/i18n"
)

// A history chart: each measurement a point at its date, time to scale, the
// zones of its scale as bands behind the line.
const (
	chartW, chartH = 320.0, 132.0
	chartPadX      = 18.0
	chartPadTop    = 24.0
	chartPadBottom = 24.0
)

// band is a zone of a scale in the units of its values.
type band struct {
	Lo, Hi float64
	Color  string
}

var indexBands = []band{{0, 35, "red"}, {35, 55, "yellow"}, {55, 75, "green"}, {75, math.Inf(1), "high"}}

func resultBands(b [3]int) []band {
	return []band{{0, float64(b[0]), "red"}, {float64(b[0]), float64(b[1]), "yellow"},
		{float64(b[1]), float64(b[2]), "green"}, {float64(b[2]), math.Inf(1), "high"}}
}

func weightBands(b [4]int) []band {
	return []band{{0, float64(b[0]), "red"}, {float64(b[0]), float64(b[1]), "yellow"}, {float64(b[1]), float64(b[2]), "green"},
		{float64(b[2]), float64(b[3]), "yellow"}, {float64(b[3]), math.Inf(1), "red"}}
}

type chartBand struct {
	Y, H  string
	Color string
}

type chartPoint struct {
	X, Y      string
	Value     string
	Date      string
	Color     string
	Anchor    string // where the date sits: the first and last keep inside the chart
	ValueDy   string // the value above the point, or under it where the line comes from above
	Last      bool
	ShowValue bool
	ShowDate  bool
}

type chart struct {
	Bands  []chartBand
	Points []chartPoint
	Line   string
}

// ok is true when there is a change to show: two points or more.
func (c chart) ok() bool { return len(c.Points) >= 2 }

func num(v float64) string { return strconv.FormatFloat(v, 'f', 1, 64) }

// historyChart lays out the points. The values axis fits the points with
// some room around them, so a change shows, not only where it is out of 100.
func historyChart(l i18n.Lang, pts []app.HistoryPoint, bands []band, format func(int) string) chart {
	if len(pts) < 2 {
		return chart{}
	}
	lo, hi := float64(pts[0].Value), float64(pts[0].Value)
	for _, p := range pts {
		lo, hi = math.Min(lo, float64(p.Value)), math.Max(hi, float64(p.Value))
	}
	pad := math.Max((hi-lo)*.3, math.Max(hi*.1, 1))
	bottom, top := math.Max(0, lo-pad), hi+pad
	innerW, innerH := chartW-2*chartPadX, chartH-chartPadTop-chartPadBottom
	y := func(v float64) float64 { return chartPadTop + innerH*(1-(v-bottom)/(top-bottom)) }
	t0, t1 := pts[0].At, pts[len(pts)-1].At
	x := func(i int, at time.Time) float64 {
		if !t1.After(t0) {
			return chartPadX + innerW*float64(i)/float64(len(pts)-1)
		}
		return chartPadX + innerW*float64(at.Sub(t0))/float64(t1.Sub(t0))
	}
	colorOf := func(v float64) string {
		for _, b := range bands {
			if v >= b.Lo && v < b.Hi {
				return b.Color
			}
		}
		return bands[len(bands)-1].Color
	}
	var c chart
	for _, b := range bands {
		from, to := math.Max(b.Lo, bottom), math.Min(b.Hi, top)
		if to <= from {
			continue
		}
		c.Bands = append(c.Bands, chartBand{Y: num(y(to)), H: num(y(from) - y(to)), Color: b.Color})
	}
	months := strings.Split(i18n.T(l, "fmt.months_short"), ",")
	date := func(at time.Time) string {
		m := ""
		if int(at.Month()) <= len(months) {
			m = strings.TrimSpace(months[at.Month()-1])
		}
		return strings.NewReplacer("{d}", strconv.Itoa(at.Day()), "{m}", m).Replace(i18n.T(l, "fmt.day_month"))
	}
	line := make([]string, 0, len(pts))
	lastX := x(len(pts)-1, t1)
	shownDate, shownValue := math.Inf(-1), math.Inf(-1)
	ys := make([]float64, len(pts))
	for i, p := range pts {
		ys[i] = y(float64(p.Value))
	}
	for i, p := range pts {
		px, py := x(i, p.At), ys[i]
		line = append(line, num(px)+","+num(py))
		last := i == len(pts)-1
		cp := chartPoint{X: num(px), Y: num(py), Value: format(p.Value), Date: date(p.At), Color: colorOf(float64(p.Value)), Last: last, Anchor: "middle", ValueDy: "-11"}
		if valueBelow(ys, i) {
			cp.ValueDy = "20"
		}
		// Dates and values only where they do not run into each other; the
		// first date and the newest of both always.
		if i == 0 || last || (px-shownDate >= 58 && lastX-px >= 58) {
			cp.ShowDate, shownDate = true, px
		}
		if last || (px-shownValue >= 36 && lastX-px >= 36) {
			cp.ShowValue, shownValue = true, px
		}
		if i == 0 {
			cp.Anchor = "start"
		} else if last {
			cp.Anchor = "end"
		}
		c.Points = append(c.Points, cp)
	}
	c.Line = strings.Join(line, " ")
	return c
}

// valueBelow is true when the line meets the point only from above, so a
// value written over it would sit on the line, and there is room under it
// above the dates.
func valueBelow(ys []float64, i int) bool {
	if ys[i]+20 > chartH-chartPadBottom+4 {
		return false
	}
	for _, j := range []int{i - 1, i + 1} {
		if j >= 0 && j < len(ys) && ys[j] >= ys[i] {
			return false
		}
	}
	return true
}
