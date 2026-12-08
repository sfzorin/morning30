// Package fitness turns a short self-test (push-ups, chair stands in 30
// seconds, plank, pull-ups) into a fitness index from 0 to 100 and into a
// starting point for a program: which ready program, how hard, how many rounds.
//
// Each test is compared with a typical result for the person's age and sex:
// the typical result scores 50 points, twice that scores 100. The index is the
// average of the four results. The reference values are rounded
// figures from common fitness-test tables; they set a starting load, they are
// not a medical assessment.
//
// Weight outside the healthy range lowers the index: the WHO body-mass-index
// zones for adults, and the WHO BMI-for-age tables by month for children
// (who_bmi.go). See Profile.WeightScale.
package fitness

import (
	"math"
	"strings"
	"time"
)

// Concerns a person can mark on the "About you" screen.
const (
	Back     = "back"
	Knees    = "knees"
	Pressure = "pressure"
	Feet     = "feet"
)

// Concerns lists the known concerns in screen order.
var Concerns = []string{Back, Knees, Pressure, Feet}

// Profile is what the person tells about themselves.
type Profile struct {
	Child      bool     // the program is for a child
	Sex        string   // m | f | b | g (as the figure setting)
	BirthYear  int      // 0 = not given
	BirthMonth int      // 1..12, 0 = not given
	Age        int      // whole years today, 0 = not known; see Aged
	Months     int      // the age in months, for the WHO tables; 0 = not known
	Height     int      // centimetres, 0 = not given
	Weight     int      // kilograms, 0 = not given
	Concerns   []string // subset of Concerns
}

// The ages a profile accepts, in whole years.
const (
	MinAge = 3
	MaxAge = 110
)

// Age turns a year and month of birth into the age on a day: whole years and
// months. Without a month the person counts as born in the middle of the
// year for the months, and keeps the plain difference of years as the age,
// so an age entered before birth dates were asked for stays what it was.
func Age(birthYear, birthMonth int, now time.Time) (years, months int) {
	if birthYear <= 0 {
		return 0, 0
	}
	years = now.Year() - birthYear
	if birthMonth < 1 || birthMonth > 12 {
		months = years*12 + int(now.Month()) - 6
	} else {
		months = years*12 + int(now.Month()) - birthMonth
		years = months / 12
	}
	if years < 0 || months < 0 {
		return 0, 0
	}
	return years, months
}

// Aged returns the profile with its age counted on the given day.
func (p Profile) Aged(now time.Time) Profile {
	p.Age, p.Months = Age(p.BirthYear, p.BirthMonth, now)
	return p
}

// ValidBirth reports whether a year and month of birth can be stored: a
// month of 1..12 or none, and a year that makes the person MinAge..MaxAge or
// none (the month may be typed first).
func ValidBirth(year, month int, now time.Time) bool {
	if month < 0 || month > 12 {
		return false
	}
	age := now.Year() - year
	return year == 0 || (age >= MinAge && age <= MaxAge)
}

// Has reports whether the profile marks concern c.
func (p Profile) Has(c string) bool {
	for _, x := range p.Concerns {
		if x == c {
			return true
		}
	}
	return false
}

// Female reports whether the norms for women and girls apply.
func (p Profile) Female() bool { return p.Sex == "f" || p.Sex == "g" }

// HasAge reports whether the profile contains a usable age.
func (p Profile) HasAge() bool { return p.Age >= MinAge && p.Age <= MaxAge }

// Results of one test. A negative value means the test was skipped.
type Results struct {
	PushUps int `json:"pushUps"`
	// Squats are chair stands in 30 seconds: sit down until the chair is
	// touched, stand up straight, arms crossed. The test was squats in one
	// minute before; the field, the column and the JSON key kept the name.
	Squats   int `json:"squats"`
	PlankSec int `json:"plankSec"` // seconds held
	PullUps  int `json:"pullUps"`
}

// ChairSeconds is how long the chair stands are counted.
const ChairSeconds = 30

const (
	MaxPushUps  = 200
	MaxSquats   = 60
	MaxPlankSec = 1200
	MaxPullUps  = 100
)

// Count is the number of exercises with a recorded result, including zero.
func (r Results) Count() int {
	count := 0
	for _, result := range [...]int{r.PushUps, r.Squats, r.PlankSec, r.PullUps} {
		if result >= 0 {
			count++
		}
	}
	return count
}

// Done reports whether at least one exercise has a recorded result.
func (r Results) Done() bool { return r.Count() > 0 }

// Clamp keeps results in a sane range (a typo must not give 100 points).
func (r Results) Clamp() Results {
	c := func(v, max int) int {
		if v < 0 {
			return -1
		}
		if v > max {
			return max
		}
		return v
	}
	return Results{PushUps: c(r.PushUps, MaxPushUps), Squats: c(r.Squats, MaxSquats),
		PlankSec: c(r.PlankSec, MaxPlankSec), PullUps: c(r.PullUps, MaxPullUps)}
}

// norm is the typical result in each test for one age band and sex.
type norm struct{ push, squat, plank, pull float64 }

// Adult bands: under 30, 30–39, 40–49, 50–59, 60 and over. The chair
// stands follow the 30-second chair-stand test: about 18 at twenty, the
// middle of the Senior Fitness Test range at sixty (Rikli & Jones).
var (
	menNorms   = []norm{{25, 19, 90, 8}, {20, 18, 80, 6}, {16, 17, 70, 5}, {12, 16, 60, 3}, {10, 15, 50, 2}}
	womenNorms = []norm{{15, 18, 75, 2}, {13, 17, 70, 1}, {11, 16, 60, 1}, {9, 15, 50, 1}, {7, 14, 40, 1}}
	// Children: 6–9, 10–13, 14–17.
	boyNorms  = []norm{{8, 16, 30, 1}, {15, 18, 50, 3}, {22, 19, 70, 6}}
	girlNorms = []norm{{6, 15, 30, 1}, {10, 17, 45, 1}, {14, 18, 60, 2}}
)

func (p Profile) norm() norm {
	if p.Child {
		band := 1
		switch {
		case p.Age > 0 && p.Age <= 9:
			band = 0
		case p.Age >= 14:
			band = 2
		}
		if p.Female() {
			return girlNorms[band]
		}
		return boyNorms[band]
	}
	band := 1
	switch {
	case p.Age > 0 && p.Age < 30:
		band = 0
	case p.Age >= 60:
		band = 4
	case p.Age >= 50:
		band = 3
	case p.Age >= 40:
		band = 2
	}
	if p.Female() {
		return womenNorms[band]
	}
	return menNorms[band]
}

func points(v int, typical float64) float64 {
	return math.Min(100, 50*float64(v)/typical)
}

// Index scores four measured exercises from 0 to 100 using the person's age band.
func Index(p Profile, r Results) (index int, ok bool) {
	if !p.HasAge() || r.Count() != 4 {
		return 0, false
	}
	n := p.norm()
	sum := points(r.PushUps, n.push) + points(r.Squats, n.squat) +
		points(r.PlankSec, n.plank) + points(r.PullUps, n.pull)
	return int(math.Round(sum / 4)), true
}

// The zones of one result against the typical one for the age and sex.
const (
	ResultLow   = iota // under half the typical result
	ResultBelow        // under 80% of it
	ResultNorm         // up to 125% of it
	ResultAbove
)

// resultBorders are where the zones above the lowest start, as parts of the
// typical result.
var resultBorders = [3]float64{.5, .8, 1.25}

// Scale is where one result stands among the zones.
type Scale struct {
	Value  int
	Zone   int     // ResultLow .. ResultAbove
	Bounds [3]int  // the lowest result of each zone above ResultLow
	Within float64 // 0..1 through the zone; the top zone ends at twice the typical result
}

// Scales places each exercise of a test among the zones, in the order
// push-ups, chair stands, plank, pull-ups. ok[i] is false for a skipped
// exercise and for all of them while the age is not known.
func (p Profile) Scales(r Results) (s [4]Scale, ok [4]bool) {
	if !p.HasAge() {
		return s, ok
	}
	n := p.norm()
	typical := [4]float64{n.push, n.squat, n.plank, n.pull}
	for i, v := range [4]int{r.PushUps, r.Squats, r.PlankSec, r.PullUps} {
		if v < 0 {
			continue
		}
		step := 1.0
		if i == 2 {
			step = 5 // plank borders in whole five seconds
		}
		s[i], ok[i] = scale(v, typical[i], step), true
	}
	return s, ok
}

func scale(v int, typical, step float64) Scale {
	s := Scale{Value: v}
	for i, part := range resultBorders {
		// The epsilon keeps a border that is a whole number (.8 × 20) from
		// rounding up past it.
		s.Bounds[i] = int(math.Max(1, math.Ceil(part*typical/step-1e-9)*step))
		if v >= s.Bounds[i] {
			s.Zone = i + 1
		}
	}
	lo, hi := 0, int(math.Max(2*typical, float64(s.Bounds[2])+step))
	if s.Zone > 0 {
		lo = s.Bounds[s.Zone-1]
	}
	if s.Zone < 3 {
		hi = s.Bounds[s.Zone]
	}
	s.Within = .5
	if hi > lo {
		s.Within = math.Max(0, math.Min(1, float64(v-lo)/float64(hi-lo)))
	}
	return s
}

// Level names for an index: "low", "fair", "good", "great".
func Level(index int) string {
	switch {
	case index >= 75:
		return "great"
	case index >= 55:
		return "good"
	case index >= 35:
		return "fair"
	}
	return "low"
}

// BMI returns the body-mass index, or 0 when height or weight is missing.
func (p Profile) BMI() float64 {
	if p.Height < 80 || p.Weight < 15 {
		return 0
	}
	h := float64(p.Height) / 100
	return float64(p.Weight) / (h * h)
}

// The weight zones, from too light to too heavy.
const (
	ZoneRedLow = iota - 2
	ZoneYellowLow
	ZoneGreen
	ZoneYellowHigh
	ZoneRedHigh
)

// Weight is where a person's weight stands among the WHO zones.
type Weight struct {
	Kg     int
	Zone   int     // ZoneRedLow .. ZoneRedHigh
	Bounds [4]int  // kilograms at the four borders between the zones, for the person's height
	Within float64 // 0..1 through the zone, from its lighter end
	Points int     // what the weight takes off the index
}

// The adult zone borders (WHO): severe thinness, underweight, overweight, obesity.
var adultBMI = [4]float64{16, 18.5, 25, 30}

const (
	yellowPoints = 5.0  // lost by the far end of a yellow zone
	redPoints    = 15.0 // lost on top of that deep in a red zone
	// A red zone is drawn, and costs more, up to this many widths of the
	// yellow zone next to it.
	redReach = 1.5
)

// zoneBorders returns the BMI at the borders between the weight zones for
// the person's age and sex.
func (p Profile) zoneBorders() ([4]float64, bool) {
	if !p.HasAge() {
		return [4]float64{}, false
	}
	months := p.Months
	if months == 0 {
		months = p.Age*12 + 6
	}
	months = max(months, whoFirstMonth)
	if months > whoLastMonth {
		return adultBMI, true
	}
	if p.Female() {
		return whoGirls[months-whoFirstMonth], true
	}
	return whoBoys[months-whoFirstMonth], true
}

// WeightScale places the person's weight among the zones. ok is false while
// the age, the height or the weight is not known.
func (p Profile) WeightScale() (w Weight, ok bool) {
	bmi := p.BMI()
	b, known := p.zoneBorders()
	if bmi == 0 || !known {
		return Weight{}, false
	}
	h := float64(p.Height) / 100
	w.Kg = p.Weight
	for i, border := range b {
		w.Bounds[i] = int(math.Round(border * h * h))
	}
	unit := func(v float64) float64 { return math.Max(0, math.Min(1, v)) }
	points := 0.0
	switch {
	case bmi < b[0]:
		depth := unit((b[0] - bmi) / (redReach * (b[1] - b[0])))
		w.Zone, w.Within, points = ZoneRedLow, 1-depth, yellowPoints+redPoints*depth
	case bmi < b[1]:
		w.Zone, w.Within = ZoneYellowLow, (bmi-b[0])/(b[1]-b[0])
		points = yellowPoints * (1 - w.Within)
	case bmi < b[2]:
		w.Zone, w.Within = ZoneGreen, (bmi-b[1])/(b[2]-b[1])
	case bmi < b[3]:
		w.Zone, w.Within = ZoneYellowHigh, (bmi-b[2])/(b[3]-b[2])
		points = yellowPoints * w.Within
	default:
		depth := unit((bmi - b[3]) / (redReach * (b[3] - b[2])))
		w.Zone, w.Within, points = ZoneRedHigh, depth, yellowPoints+redPoints*depth
	}
	w.Points = int(math.Round(points))
	return w, true
}

// WeightPoints is what the person's weight takes off the index: nothing in
// the green zone or while the weight cannot be judged.
func (p Profile) WeightPoints() int {
	w, _ := p.WeightScale()
	return w.Points
}

// WithWeight lowers an index of the four exercises by the weight's points.
func WithWeight(index, points int) int { return max(0, index-points) }

// Plan is where the program starts.
type Plan struct {
	Program string // ready-program key
	Level   int    // difficulty −3..+3
	Rounds  int    // rounds of the main part
}

// Recommend picks the program and its starting load from the index with the
// weight counted in. hasIndex is false when the person skipped the test: the
// load then stays at the defaults.
func Recommend(p Profile, index int, hasIndex bool) Plan {
	plan := Plan{Program: program(p), Level: 0, Rounds: 2}
	if hasIndex {
		switch Level(index) {
		case "low":
			plan.Level = -2
		case "fair":
			plan.Level = 0
		case "good":
			plan.Level = 1
		case "great":
			plan.Level, plan.Rounds = 2, 3
		}
	}
	// Go easier where the body asks for it.
	if !p.Child && p.BMI() >= 32 {
		plan.Level--
	}
	if p.Has(Knees) {
		plan.Level--
	}
	if p.Has(Pressure) || (!p.Child && p.Age >= 60) {
		plan.Level = min(plan.Level, 0)
		plan.Rounds = min(plan.Rounds, 2)
	}
	plan.Level = max(-3, min(3, plan.Level))
	return plan
}

func program(p Profile) string {
	if p.Child {
		switch {
		case p.Has(Back):
			return "kidsposture"
		case p.Has(Feet):
			return "kidsfeet"
		}
		return "kids30"
	}
	switch {
	case p.Has(Back):
		return "backcare"
	case p.Has(Feet):
		return "feet"
	case p.Has(Pressure) || p.Age >= 50:
		return "age50"
	}
	return "demo"
}

// ParseConcerns reads a comma-separated list, keeping known concerns only.
func ParseConcerns(s string) []string {
	var out []string
	for _, c := range Concerns {
		for _, part := range strings.Split(s, ",") {
			if strings.TrimSpace(part) == c {
				out = append(out, c)
				break
			}
		}
	}
	return out
}

// Tables are the reference values this package scores with, for the phone
// app, which carries a copy and must score the same.
type Tables struct {
	Men      [][4]float64 `json:"men"` // push-ups, chair stands, plank seconds, pull-ups; by adult age band
	Women    [][4]float64 `json:"women"`
	Boys     [][4]float64 `json:"boys"` // by child age band
	Girls    [][4]float64 `json:"girls"`
	WHOBoys  [][4]float64 `json:"whoBoys"` // weight-zone borders by month of age, from WHOFirst
	WHOGirls [][4]float64 `json:"whoGirls"`
	WHOFirst int          `json:"whoFirst"`
	AdultBMI [4]float64   `json:"adultBmi"`
	Max      [4]int       `json:"max"` // the highest result of each exercise
}

// ExportTables returns the reference values.
func ExportTables() Tables {
	rows := func(norms []norm) [][4]float64 {
		out := make([][4]float64, len(norms))
		for i, n := range norms {
			out[i] = [4]float64{n.push, n.squat, n.plank, n.pull}
		}
		return out
	}
	return Tables{
		Men: rows(menNorms), Women: rows(womenNorms), Boys: rows(boyNorms), Girls: rows(girlNorms),
		WHOBoys: whoBoys[:], WHOGirls: whoGirls[:], WHOFirst: whoFirstMonth, AdultBMI: adultBMI,
		Max: [4]int{MaxPushUps, MaxSquats, MaxPlankSec, MaxPullUps},
	}
}
