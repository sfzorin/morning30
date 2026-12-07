// Package path defines the URL path model for the app.
package path

// Page is the matched route variant (index into the path pattern).
type Page int

const (
	Home Page = iota
	Login
	Register
	Day
	Settings
	Library
	Start
	Today
	Programs
	Editor
	Program
	SettingsExercises
	Test
	Fitness
	Coach
)

// Path is the single path model. The Day field is populated for /day/:Day.
type Path struct {
	Page   Page `path:"/ | /login | /register | /day/:Day | /settings | /library | /start | /today | /programs | /editor | /program | /settings/exercises | /test | /fitness | /coach"`
	Day    int
	From   string `query:"from,omitempty"`
	Course string `query:"course,omitempty"`
}

const (
	ProfileSettingsURL    = "/settings#profile"
	AssessmentSettingsURL = "/settings#assessment"
)
