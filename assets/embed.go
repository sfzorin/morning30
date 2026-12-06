// Package assets manages embedded static files for the application.
// Files are embedded at compile time using Go's embed directive,
// then served via Doors middleware or used as managed resources.
package assets

import (
	"bytes"
	"embed"
	"io/fs"
)

// Style is the embedded CSS content served as a Doors managed resource.
//
//go:embed style.css
var Style []byte

// EditorView remembers the chosen day even before the editor is hydrated.
//
//go:embed editor-view.js
var editorView []byte

// EarlyControls runs while the document is parsed, before Doors attaches event handlers.
//
//go:embed early-controls.js
var earlyControls []byte

// Install the editor listener before the general early-click listener, in a single request.
var EarlyControls = bytes.Join([][]byte{editorView, earlyControls}, []byte("\n"))

// Player is the client-side workout engine, served as a managed inline script.
//
//go:embed player.js
var Player []byte

// WorkoutState stores interrupted workouts and retries unacknowledged finishes.
//
//go:embed workout-state.js
var WorkoutState []byte

// PersistentPlayer initializes the shared store before the page's player runs.
func PersistentPlayer() []byte {
	return append(append([]byte{}, WorkoutState...), Player...)
}

// AppBridge connects the site to the iPhone and Android apps (reminder).
//
//go:embed app-bridge.js
var AppBridge []byte

// FitnessTest runs the voice-guided fitness self-test.
//
//go:embed fitness-test.js
var FitnessTest []byte

//go:embed workout-home.js
var workoutHome []byte

func WorkoutHome() []byte {
	return append(append([]byte{}, WorkoutState...), workoutHome...)
}

// ExUpload wires the exercise-JSON file picker to its textarea (read via
// FileReader so the server only ever receives text). Served as an inline script.
//
//go:embed exupload.js
var ExUpload []byte

// static holds the static/ directory tree (icons, manifest, sw, exercise SVGs),
// embedded recursively and exposed via Static() for the UseFS middleware.
//
//go:embed static
var static embed.FS

// Static returns an fs.FS rooted at the static/ subdirectory.
func Static() fs.FS {
	sub, err := fs.Sub(static, "static")
	if err != nil {
		panic(err)
	}
	return sub
}

// CoachScroll keeps the AI coach conversation scrolled to its newest message.
//
//go:embed coach.js
var CoachScroll []byte
