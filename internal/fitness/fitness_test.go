package fitness

import (
	"testing"
	"time"

	"morning30/internal/content"
)

func TestIndexMatchesNorms(t *testing.T) {
	man40 := Profile{Sex: "m", Age: 41}
	// Exactly the typical results score 50; twice that caps at 100.
	if got, ok := Index(man40, Results{16, 17, 70, 5}); !ok || got != 50 {
		t.Fatalf("typical man 40-49 = %d %v, want 50", got, ok)
	}
	if got, _ := Index(man40, Results{40, 40, 200, 20}); got != 100 {
		t.Fatalf("strong man = %d, want 100", got)
	}
	for _, partial := range []Results{{16, 17, 70, -1}, {-1, 60, -1, -1}, {-1, -1, -1, -1}} {
		if _, ok := Index(man40, partial); ok {
			t.Errorf("partial results %+v produced an index", partial)
		}
	}
	for _, age := range []int{0, 2, 111} {
		if _, ok := Index(Profile{Age: age}, Results{40, 80, 200, 20}); ok {
			t.Errorf("complete results without a valid age (%d) produced an index", age)
		}
	}
	if got, ok := Index(man40, Results{0, 0, 0, 0}); !ok || got != 0 {
		t.Errorf("four measured zeros = %d %v, want 0 true", got, ok)
	}
	// The same result means more for an older woman.
	young, _ := Index(Profile{Sex: "m", Age: 25}, Results{12, 15, 60, 0})
	older, _ := Index(Profile{Sex: "f", Age: 62}, Results{12, 15, 60, 0})
	if older <= young {
		t.Fatalf("older woman %d should score above young man %d", older, young)
	}
	// Children have their own norms.
	kid, _ := Index(Profile{Child: true, Sex: "b", Age: 8}, Results{8, 16, 30, 1})
	if kid != 50 {
		t.Fatalf("typical boy = %d, want 50", kid)
	}
}

func TestScales(t *testing.T) {
	man35 := Profile{Sex: "m", Age: 35} // typical: 20 push-ups, 18 stands, 80 s, 6 pull-ups
	s, ok := man35.Scales(Results{PushUps: 18, Squats: 13, PlankSec: 130, PullUps: -1})
	if ok != [4]bool{true, true, true, false} {
		t.Fatalf("ok = %v", ok)
	}
	want := []struct {
		bounds [3]int
		zone   int
	}{{[3]int{10, 16, 25}, ResultNorm}, {[3]int{9, 15, 23}, ResultBelow}, {[3]int{40, 65, 100}, ResultAbove}}
	for i, w := range want {
		if s[i].Bounds != w.bounds || s[i].Zone != w.zone {
			t.Errorf("exercise %d: bounds %v zone %d, want %v %d", i, s[i].Bounds, s[i].Zone, w.bounds, w.zone)
		}
	}
	// A border belongs to the zone it starts; the top zone runs to twice the typical result.
	if got := scale(16, 20, 1); got.Zone != ResultNorm || got.Within != 0 {
		t.Errorf("16 of 20 = %+v, want the start of the norm", got)
	}
	if got := scale(40, 20, 1); got.Zone != ResultAbove || got.Within != 1 {
		t.Errorf("40 of 20 = %+v, want the end of the top zone", got)
	}
	if got := scale(0, 20, 1); got.Zone != ResultLow || got.Within != 0 {
		t.Errorf("0 of 20 = %+v", got)
	}
	// One pull-up typical: no result falls in the yellow zone, nothing breaks.
	if got := scale(1, 1, 1); got.Bounds != [3]int{1, 1, 2} || got.Zone != ResultNorm {
		t.Errorf("1 of 1 = %+v", got)
	}
	if _, ok := (Profile{}).Scales(Results{1, 1, 1, 1}); ok != [4]bool{} {
		t.Errorf("scales without an age: %v", ok)
	}
}

func TestLevels(t *testing.T) {
	for index, want := range map[int]string{0: "low", 34: "low", 35: "fair", 54: "fair", 55: "good", 74: "good", 75: "great", 100: "great"} {
		if got := Level(index); got != want {
			t.Errorf("Level(%d) = %s, want %s", index, got, want)
		}
	}
}

func TestRecommend(t *testing.T) {
	cases := []struct {
		name  string
		p     Profile
		index int
		has   bool
		want  Plan
	}{
		{"fit adult", Profile{Sex: "m", Age: 35}, 80, true, Plan{"demo", 2, 3}},
		{"good with back", Profile{Sex: "m", Age: 41, Concerns: []string{Back}}, 57, true, Plan{"backcare", 1, 2}},
		{"beginner", Profile{Sex: "f", Age: 30}, 20, true, Plan{"demo", -2, 2}},
		{"no test", Profile{Sex: "f", Age: 30, Concerns: []string{Feet}}, 0, false, Plan{"feet", 0, 2}},
		{"over 60 stays gentle", Profile{Sex: "m", Age: 66}, 90, true, Plan{"age50", 0, 2}},
		{"pressure", Profile{Sex: "f", Age: 45, Concerns: []string{Pressure}}, 60, true, Plan{"age50", 0, 2}},
		{"knees and weight", Profile{Sex: "m", Age: 38, Height: 175, Weight: 105, Concerns: []string{Knees}}, 40, true, Plan{"demo", -2, 2}},
		{"child posture", Profile{Child: true, Sex: "g", Age: 11, Concerns: []string{Back}}, 50, true, Plan{"kidsposture", 0, 2}},
		{"child", Profile{Child: true, Sex: "b", Age: 7}, 80, true, Plan{"kids30", 2, 3}},
	}
	for _, c := range cases {
		if got := Recommend(c.p, c.index, c.has); got != c.want {
			t.Errorf("%s: %+v, want %+v", c.name, got, c.want)
		}
	}
}

// Every recommended program exists in the catalog.
func TestRecommendedProgramsExist(t *testing.T) {
	for _, child := range []bool{false, true} {
		for _, c := range append([]string{""}, Concerns...) {
			for _, age := range []int{8, 30, 55} {
				key := program(Profile{Child: child, Age: age, Concerns: []string{c}})
				if _, ok := content.ReadyByKey(key); !ok {
					t.Errorf("program %q is not in the catalog", key)
				}
			}
		}
	}
}

func TestParseConcerns(t *testing.T) {
	got := ParseConcerns("feet, back,unknown")
	if len(got) != 2 || got[0] != Back || got[1] != Feet {
		t.Fatalf("ParseConcerns = %v", got)
	}
}

func TestAgeFromBirth(t *testing.T) {
	day := func(y int, m time.Month) time.Time { return time.Date(y, m, 15, 12, 0, 0, 0, time.UTC) }
	for _, c := range []struct {
		year, month   int
		now           time.Time
		years, months int
	}{
		{1984, 9, day(2026, time.December), 42, 507},
		{1984, 9, day(2026, time.August), 41, 503},
		{1984, 9, day(2026, time.September), 42, 504},
		{2018, 8, day(2026, time.December), 8, 100},
		// No month: the age is the difference of the years, the months count from mid-year.
		{1984, 0, day(2026, time.January), 42, 499},
		{1984, 0, day(2026, time.December), 42, 510},
		{0, 0, day(2026, time.December), 0, 0},
		{0, 5, day(2026, time.December), 0, 0},
		{2027, 1, day(2026, time.December), 0, 0},
	} {
		years, months := Age(c.year, c.month, c.now)
		if years != c.years || months != c.months {
			t.Errorf("Age(%d, %d, %s) = %d years, %d months; want %d, %d", c.year, c.month, c.now.Format("2006-01"), years, months, c.years, c.months)
		}
	}
	now := day(2026, time.December)
	for _, c := range []struct {
		year, month int
		ok          bool
	}{{0, 0, true}, {0, 3, true}, {0, 13, false}, {2023, 0, true}, {2023, 12, true}, {2024, 1, false}, {1916, 1, true}, {1915, 1, false}, {1984, 13, false}, {1984, -1, false}} {
		if ValidBirth(c.year, c.month, now) != c.ok {
			t.Errorf("ValidBirth(%d, %d) = %v, want %v", c.year, c.month, !c.ok, c.ok)
		}
	}
}

func TestWeightScale(t *testing.T) {
	adult := func(weight int) Profile { return Profile{Sex: "m", Age: 42, Months: 507, Height: 175, Weight: weight} }
	for _, c := range []struct {
		name   string
		p      Profile
		zone   int
		points int
		bounds [4]int
	}{
		{"adult, green", adult(72), ZoneGreen, 0, [4]int{49, 57, 77, 92}},
		{"adult, yellow above", adult(84), ZoneYellowHigh, 2, [4]int{49, 57, 77, 92}},
		{"adult, red above", adult(100), ZoneRedHigh, 10, [4]int{49, 57, 77, 92}},
		{"adult, far above", adult(140), ZoneRedHigh, 20, [4]int{49, 57, 77, 92}},
		{"adult, yellow below", adult(52), ZoneYellowLow, 3, [4]int{49, 57, 77, 92}},
		{"adult, red below", adult(44), ZoneRedLow, 12, [4]int{49, 57, 77, 92}},
		{"adult, far below", adult(30), ZoneRedLow, 20, [4]int{49, 57, 77, 92}},
		// An adult without a month of birth, or with only an age, is judged the same.
		{"adult by age alone", Profile{Sex: "f", Age: 30, Height: 175, Weight: 84}, ZoneYellowHigh, 2, [4]int{49, 57, 77, 92}},
		// A girl of 8 years 4 months: the WHO table for month 100.
		{"girl, yellow above", Profile{Child: true, Sex: "g", Age: 8, Months: 100, Height: 130, Weight: 33}, ZoneYellowHigh, 3, [4]int{20, 22, 30, 35}},
		{"girl, green", Profile{Child: true, Sex: "g", Age: 8, Months: 100, Height: 130, Weight: 27}, ZoneGreen, 0, [4]int{20, 22, 30, 35}},
		// A boy of the same age and size is judged by the boys' table.
		{"boy, yellow above", Profile{Child: true, Sex: "b", Age: 8, Months: 100, Height: 130, Weight: 33}, ZoneYellowHigh, 4, [4]int{21, 23, 30, 34}},
		// Under five the overweight border is +2 SD, so the same BMI is green.
		{"girl of four", Profile{Child: true, Sex: "g", Age: 4, Months: 54, Height: 104, Weight: 19}, ZoneGreen, 0, [4]int{13, 14, 20, 23}},
		// Nineteen and one month is the first adult month.
		{"last child month", Profile{Sex: "m", Age: 19, Months: 228, Height: 175, Weight: 78}, ZoneYellowHigh, 0, [4]int{49, 54, 78, 91}},
		{"first adult month", Profile{Sex: "m", Age: 19, Months: 229, Height: 175, Weight: 78}, ZoneYellowHigh, 0, [4]int{49, 57, 77, 92}},
	} {
		w, ok := c.p.WeightScale()
		if !ok || w.Zone != c.zone || w.Points != c.points || w.Bounds != c.bounds || w.Kg != c.p.Weight || w.Within < 0 || w.Within > 1 {
			t.Errorf("%s: %+v, %v; want zone %d, %d points, borders %v", c.name, w, ok, c.zone, c.points, c.bounds)
		}
		if c.p.WeightPoints() != c.points {
			t.Errorf("%s: WeightPoints = %d, want %d", c.name, c.p.WeightPoints(), c.points)
		}
	}
	for name, p := range map[string]Profile{
		"no age":    {Sex: "m", Height: 175, Weight: 100},
		"no height": {Sex: "m", Age: 42, Weight: 100},
		"no weight": {Sex: "m", Age: 42, Height: 175},
	} {
		if w, ok := p.WeightScale(); ok || p.WeightPoints() != 0 {
			t.Errorf("%s: judged as %+v", name, w)
		}
	}
	// The lighter end of a zone is 0, the heavier end is 1.
	if w, _ := adult(57).WeightScale(); w.Zone != ZoneGreen || w.Within > 0.05 {
		t.Errorf("the light end of green: %+v", w)
	}
	if w, _ := adult(140).WeightScale(); w.Within != 1 {
		t.Errorf("deep in red above: %+v", w)
	}
	if w, _ := adult(30).WeightScale(); w.Within != 0 {
		t.Errorf("deep in red below: %+v", w)
	}
	if WithWeight(49, 10) != 39 || WithWeight(5, 20) != 0 || WithWeight(49, 0) != 49 {
		t.Error("WithWeight lowers the index and stops at zero")
	}
}

// The weight tables grow with age without gaps or jumps inside one WHO reference.
func TestWHOTables(t *testing.T) {
	for name, table := range map[string][][4]float64{"boys": whoBoys[:], "girls": whoGirls[:]} {
		if len(table) != whoLastMonth-whoFirstMonth+1 {
			t.Fatalf("%s: %d rows", name, len(table))
		}
		for i, row := range table {
			if !(row[0] < row[1] && row[1] < row[2] && row[2] < row[3]) || row[0] < 10 || row[3] > 37 {
				t.Errorf("%s, month %d: %v", name, i+whoFirstMonth, row)
			}
			// Month 61 switches from the standards for under-fives to the 5-19 reference.
			if i > 0 && i+whoFirstMonth != 61 {
				for k := range row {
					if d := row[k] - table[i-1][k]; d > 0.25 || d < -0.25 {
						t.Errorf("%s, month %d, border %d jumps by %.3f", name, i+whoFirstMonth, k, d)
					}
				}
			}
		}
	}
}
