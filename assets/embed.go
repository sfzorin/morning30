// Package assets manages embedded static files for the application.
// Files are embedded at compile time using Go's embed directive,
// then served with content-hashed immutable URLs or under /static/.
package assets

import (
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"io/fs"
	"net/http"
)

// Style is the embedded CSS content.
//
//go:embed style.css
var Style []byte

// UI is the progressive-enhancement client script for swaps, autosave, and modals.
//
//go:embed ui.js
var UI []byte

// Player is the client-side workout engine, served as an inline script.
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

// CoachScroll keeps the AI coach conversation scrolled to its newest message.
//
//go:embed coach.js
var CoachScroll []byte

// static holds the static/ directory tree (icons, manifest, sw, exercise SVGs),
// embedded recursively and exposed via Static().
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

var (
	stylePath = hashedAssetPath("main", "css", Style)
	uiPath    = hashedAssetPath("ui", "js", UI)
)

func hashedAssetPath(name, ext string, content []byte) string {
	sum := sha256.Sum256(content)
	return "/static/_/" + name + "." + hex.EncodeToString(sum[:6]) + "." + ext
}

// StylePath returns the content-hashed URL for style.css.
func StylePath() string { return stylePath }

// UIPath returns the content-hashed URL for ui.js.
func UIPath() string { return uiPath }

// StaticHandler returns an http.Handler serving /static/... including
// content-hashed CSS/JS bundles and embedded PWA icons/manifest/service worker.
func StaticHandler() http.Handler {
	fileServer := http.StripPrefix("/static/", http.FileServer(http.FS(Static())))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case stylePath:
			w.Header().Set("Content-Type", "text/css; charset=utf-8")
			w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
			_, _ = w.Write(Style)
			return
		case uiPath:
			w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
			w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
			_, _ = w.Write(UI)
			return
		case "/static/sw.js":
			w.Header().Set("Cache-Control", "no-cache")
		default:
			w.Header().Set("Cache-Control", "public, max-age=86400")
		}
		fileServer.ServeHTTP(w, r)
	})
}
