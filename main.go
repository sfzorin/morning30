// Command morning is a mobile-first PWA for a 30-day morning-exercise program,
// built on the doors framework. See internal/* for content, i18n, db and auth.
package main

import (
	"context"
	_ "embed"
	"log"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"morning30/assets"
	"morning30/internal/app"
	"morning30/internal/appapi"
	"morning30/internal/applelogin"
	"morning30/internal/auth"
	"morning30/internal/db"
	"morning30/internal/googlelogin"
	"morning30/internal/i18n"
	"morning30/internal/landing"
	"morning30/path"

	"github.com/doors-dev/doors"
	"github.com/doors-dev/gox"
)

// bodyCore is the shared figure-math ES module: joints()/constraints (used by the 3D
// editor's mini-projections) + the legacy SVG figure. Served at /body/core.mjs.
//
//go:embed body/core.mjs
var bodyCore []byte

// bodyR3D is the Three.js + Mixamo-rig 3D mannequin editor, served at /body (and /body3d).
//
//go:embed body/web/r3d.html
var bodyR3D []byte

// bodyShot is the headless single-pose figure renderer, served at /body/shot.
//
//go:embed body/web/shot.html
var bodyShot []byte

// bodyPoses is the per-exercise pose table used by the shot renderer.
//
//go:embed body/poses.mjs
var bodyPoses []byte

// bodyShotGrid renders every pose to a contact sheet (review tool), served at /body/shotgrid.
//
//go:embed body/web/shotgrid.html
var bodyShotGrid []byte

func main() {
	// MORNING_DB is what the container (Dockerfile / docker-compose) sets to the
	// persistent /data volume; DANI_DB is kept as a legacy fallback.
	dbPath := os.Getenv("MORNING_DB")
	if dbPath == "" {
		dbPath = os.Getenv("DANI_DB")
	}
	if dbPath == "" {
		dbPath = "morning.db"
	}
	database, err := db.Open(dbPath)
	if err != nil {
		log.Fatalf("open db: %v", err)
	}
	defer database.Close()
	app.DB = database
	app.SeedBuiltins() // populate the global exercise library (idempotent)
	app.SnapshotAll()  // copy leftover named plans into personal files

	apple, appleErr := applelogin.Load()
	if appleErr != nil {
		log.Print("Sign in with Apple disabled: invalid provider configuration")
	}
	a := doors.NewApp(func(ctx context.Context, r doors.Request) gox.Comp {
		// Bootstrap the shared reactive session once per browser session.
		src := doors.SessionStore(ctx).Init(auth.StoreKey{}, func() any {
			lang := string(i18n.FromAcceptLanguage(r.RequestHeader().Get("Accept-Language")))

			s := auth.Session{Lang: lang, Rest: 20}
			// Existing (real or guest) session via cookie.
			if c, err := r.GetCookie("session"); err == nil {
				if u, ok, _ := database.SessionUser(c.Value); ok {
					s = app.SessionFromUser(u)
				}
			}
			source := doors.NewSource(s)
			rememberBrowserSession(ctx, source)
			return source
		}).(doors.Source[auth.Session])
		ua := r.RequestHeader().Get("User-Agent")
		return App{auth: src, googleSignIn: auth.GoogleConfigured() && googlelogin.SupportedBrowser(ua), appleSignIn: apple.Available(ua)}
	},
		// Safari on http://localhost needs a non-secure session cookie.
		// Mobile networks and DPI often stall half-duplex streaming POST bodies
		// and slow down the first background sync; avoid the 30 s instance kill
		// (410 → location.reload) that resets workouts and trips old TWA builds.
		doors.WithConf(doors.Conf{
			ServerSessionCookieNoSecure:     true,
			SolitaireDisableReportStreaming: true,
			InstanceConnectTimeout:          5 * time.Minute,
		}),
	)

	// Serve embedded static files (icons, manifest, service worker, illustrations).
	a.Use(doors.UseFS("/static", assets.Static(), doors.CacheControlStatic))

	// /body — standalone interactive 3D mannequin editor (separate from the workout app).
	mux := http.NewServeMux()
	mux.Handle("GET /about", http.RedirectHandler(path.ProfileSettingsURL, http.StatusSeeOther))
	mux.HandleFunc("/body", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write(bodyR3D)
	})
	mux.HandleFunc("/body/core.mjs", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
		w.Write(bodyCore)
	})
	mux.HandleFunc("/body3d", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write(bodyR3D)
	})
	mux.HandleFunc("/body/shot", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write(bodyShot)
	})
	mux.HandleFunc("/body/poses.mjs", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
		w.Write(bodyPoses)
	})
	mux.HandleFunc("/body/shotgrid", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write(bodyShotGrid)
	})
	// /body/models/ — drop-in GLB mannequins (e.g. m.glb / f.glb exported from Mixamo),
	// served from disk so swapping a model needs no rebuild. The 3D editor loads these
	// first and falls back to CDN stand-ins if absent.
	mux.Handle("/body/models/", http.StripPrefix("/body/models/", http.FileServer(http.Dir("body/web/models"))))

	// Public "… in 30 days" course pages (plain HTML, no session).
	landing.Register(mux)
	googlelogin.Register(mux, database, endLoginSessions)
	revokeCtx, stopRevocations := context.WithCancel(context.Background())
	defer stopRevocations()
	apple.Register(revokeCtx, mux, database, endLoginSessions)

	// Browsers and crawlers ask for /favicon.ico on their own: answer with the sun.
	mux.HandleFunc("/favicon.ico", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "public, max-age=86400")
		http.ServeFileFS(w, r, assets.Static(), "icon-192.png")
	})

	// SEO: robots + sitemap (the landing page plus the public course pages).
	mux.HandleFunc("/robots.txt", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		// The public pages are the home page, the course catalog and the
		// privacy policy; the app's own screens are personal and stay out.
		w.Write([]byte("User-agent: *\nAllow: /\n" +
			"Disallow: /login\nDisallow: /register\nDisallow: /settings\nDisallow: /program\nDisallow: /programs\n" +
			"Disallow: /today\nDisallow: /library\nDisallow: /editor\nDisallow: /day/\nDisallow: /start\n" +
			"Disallow: /coach\nDisallow: /about\nDisallow: /test\nDisallow: /fitness\nDisallow: /api/\n" +
			"Sitemap: https://morning30.com/sitemap.xml\n"))
	})
	mux.HandleFunc("/sitemap.xml", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/xml; charset=utf-8")
		var courses strings.Builder
		for _, u := range landing.SitemapURLs() {
			courses.WriteString(`<url><loc>` + u + `</loc><changefreq>weekly</changefreq><priority>0.8</priority></url>`)
		}
		w.Write([]byte(`<?xml version="1.0" encoding="UTF-8"?>` +
			`<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">` +
			`<url><loc>https://morning30.com/</loc><changefreq>weekly</changefreq><priority>1.0</priority></url>` +
			courses.String() +
			`</urlset>`))
	})

	mux.Handle("GET /poses/{id}", http.HandlerFunc(app.ServePose))
	mux.HandleFunc("/api/workouts/complete", app.CompleteWorkoutHTTP)
	mux.HandleFunc("/api/fitness/test", app.FitnessTestHTTP)
	appapi.Register(mux, database)

	mux.Handle("/", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Add("Vary", "User-Agent")
		a.ServeHTTP(w, r)
	}))

	addr := ":8080"
	if port := strings.TrimSpace(os.Getenv("PORT")); port != "" {
		addr = ":" + port
	}
	log.Printf("morning30 listening on %s", addr)
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatal(err)
	}
}

// Open Doors sessions cache their user independently of the database cookie.
// Close old tabs when OAuth changes identity, including any tabs still acting
// as a guest whose account was just upgraded.
var browserSessions sync.Map

type browserSession struct {
	ctx  context.Context
	auth doors.Source[auth.Session]
}

func rememberBrowserSession(ctx context.Context, src doors.Source[auth.Session]) {
	id := doors.SessionId(ctx)
	sessionCtx := doors.SessionContext(ctx)
	browserSessions.Store(id, browserSession{sessionCtx, src})
	context.AfterFunc(sessionCtx, func() { browserSessions.Delete(id) })
}

func endLoginSessions(current string, upgradedGuest int64) {
	if value, ok := browserSessions.Load(current); ok {
		doors.SessionEnd(value.(browserSession).ctx)
	}
	if upgradedGuest != 0 {
		browserSessions.Range(func(_, value any) bool {
			browser := value.(browserSession)
			user := browser.auth.Get()
			if user.IsGuest && user.UserID == upgradedGuest {
				doors.SessionEnd(browser.ctx)
			}
			return true
		})
	}
}
