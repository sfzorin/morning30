// Package pages holds the stateless HTTP handlers and typed HTML views for
// every screen of the morning30 web application.
package pages

import (
	"fmt"
	"io"
	"net/http"
	"strings"

	"morning30/assets"
	"morning30/internal/app"
	"morning30/internal/auth"
	"morning30/internal/db"
	h "morning30/internal/htmlx"
	"morning30/internal/i18n"
)

const (
	defaultTitle = "morning30.com — 30-day morning workout"
	jsonLDApp    = `{"@context":"https://schema.org","@type":"WebApplication","name":"morning30.com","url":"https://morning30.com/","applicationCategory":"HealthApplication","operatingSystem":"Web","browserRequirements":"Requires JavaScript","offers":{"@type":"Offer","price":"0","priceCurrency":"USD"},"description":"A free, voice-guided 30-day morning workout you can do anywhere with just a mat.","inLanguage":["en","ru","tr","de","es","fr","it","pt","pl","nl","sv","da","nb","fi","cs","ro","hu","el","ja","ko","zh-Hans","zh-Hant","id","vi","th","ar","he","fa"]}`
	dataShimJS   = `window.__m30Clean=[];window.$data=function(k){var els=document.querySelectorAll('script[data-m30-json="'+k+'"]');var el=els.length?els[els.length-1]:null;return el?JSON.parse(el.textContent):null;};window.$sys={clean:function(fn){if(typeof fn==="function")window.__m30Clean.push(fn);}};window.__m30FlushClean=function(){var list=window.__m30Clean.splice(0);for(var i=0;i<list.length;i++){try{list[i]();}catch(_){}}};window.addEventListener("pagehide",window.__m30FlushClean);`
	swBootJS     = `if("serviceWorker"in navigator){navigator.serviceWorker.register("/static/sw.js").catch(function(){})}window.addEventListener("pageshow",function(e){if(e.persisted&&!/^\/(day\/|start$|test$)/.test(location.pathname))location.reload()})`
)

// Config configures the stateless web UI handler.
type Config struct {
	DB *db.DB
	// Session, if non-nil, overrides cookie-based session lookup (used by UI tests).
	Session      *auth.Session
	GoogleSignIn func(*http.Request) bool
	AppleSignIn  func(*http.Request) bool
}

type server struct {
	cfg Config
}

func (s *server) database() *db.DB {
	if s.cfg.DB != nil {
		return s.cfg.DB
	}
	return app.DB
}

func (s *server) googleEnabled(r *http.Request) bool {
	return s.cfg.GoogleSignIn != nil && s.cfg.GoogleSignIn(r)
}

func (s *server) appleEnabled(r *http.Request) bool {
	return s.cfg.AppleSignIn != nil && s.cfg.AppleSignIn(r)
}

func (s *server) sessionFor(r *http.Request) auth.Session {
	if s.cfg.Session != nil {
		return *s.cfg.Session
	}
	lang := langFromRequest(r)
	sess := auth.Session{Lang: lang, Rest: 20}
	if d := s.database(); d != nil {
		if c, err := r.Cookie("session"); err == nil && c.Value != "" {
			if u, ok, _ := d.SessionUser(c.Value); ok {
				sess = app.SessionFromUser(u)
			}
		}
	}
	return sess
}

func langFromRequest(r *http.Request) string {
	if c, err := r.Cookie("lang"); err == nil && i18n.Valid(c.Value) {
		return c.Value
	}
	return string(i18n.FromAcceptLanguage(r.Header.Get("Accept-Language")))
}

func setLangCookie(w http.ResponseWriter, code string) {
	http.SetCookie(w, &http.Cookie{
		Name:     "lang",
		Value:    code,
		Path:     "/",
		MaxAge:   int(auth.SessionTTL.Seconds()),
		SameSite: http.SameSiteLaxMode,
	})
}

func isSwap(r *http.Request) bool {
	return r.Header.Get("X-M30-Swap") == "1"
}

// redirectOrRender sends a 303 See Other redirect (which both standard browser
// form submissions and fetch() follow cleanly).
func redirect(w http.ResponseWriter, r *http.Request, dest string) {
	if dest == "" || !strings.HasPrefix(dest, "/") || strings.HasPrefix(dest, "//") {
		dest = "/"
	}
	http.Redirect(w, r, dest, http.StatusSeeOther)
}

// NewHandler builds the stateless HTTP handler for all web UI pages and form actions.
func NewHandler(cfg Config) http.Handler {
	s := &server{cfg: cfg}
	mux := http.NewServeMux()

	mux.Handle("GET /static/", assets.StaticHandler())

	// Public & authentication endpoints
	mux.HandleFunc("GET /login", s.handleLoginGet)
	mux.HandleFunc("POST /login", s.handleLoginPost)
	mux.HandleFunc("GET /register", s.handleRegisterGet)
	mux.HandleFunc("POST /register", s.handleRegisterPost)
	mux.HandleFunc("POST /auth/guest", s.handleGuestPost)
	mux.HandleFunc("POST /auth/lang", s.handleLangPost)
	mux.HandleFunc("POST /logout", s.handleLogoutPost)

	// App GET screens (unauthenticated visitors see the sign-in screen)
	mux.HandleFunc("GET /{$}", s.withAuthGet(s.handleHomeGet))
	mux.HandleFunc("GET /start", s.withAuthGet(s.handleStartGet))
	mux.HandleFunc("GET /day/{day}", s.withAuthGet(s.handleDayGet))
	mux.HandleFunc("GET /test", s.withAuthGet(s.handleTestGet))
	mux.HandleFunc("GET /fitness", s.withAuthGet(s.handleFitnessGet))
	mux.HandleFunc("GET /today", s.withAuthGet(s.handleTodayGet))
	mux.HandleFunc("GET /programs", s.withAuthGet(s.handleProgramsGet))
	mux.HandleFunc("GET /library", s.withAuthGet(s.handleLibraryGet))
	mux.HandleFunc("GET /settings", s.withAuthGet(s.handleSettingsGet))
	mux.HandleFunc("GET /program", s.withAuthGet(s.handleProgramSettingsGet))
	mux.HandleFunc("GET /settings/exercises", s.withAuthGet(s.handleCustomExercisesGet))
	mux.HandleFunc("GET /editor", s.withAuthGet(s.handleEditorGet))
	mux.HandleFunc("GET /coach", s.withAuthGet(s.handleCoachGet))

	// JSON file downloads
	mux.HandleFunc("GET /api/program/workout.json", s.withAuthGet(s.handleProgramDownload))
	mux.HandleFunc("GET /api/exercises/{id}/workout.json", s.withAuthGet(s.handleExerciseDownload))

	// App POST actions
	mux.HandleFunc("POST /today/remove", s.withAuthPost(s.handleTodayRemove))
	mux.HandleFunc("POST /today/replace", s.withAuthPost(s.handleTodayReplace))

	mux.HandleFunc("POST /programs/select", s.withAuthPost(s.handleProgramsSelect))
	mux.HandleFunc("POST /programs/star", s.withAuthPost(s.handleProgramsStar))
	mux.HandleFunc("POST /programs/unselect", s.withAuthPost(s.handleProgramsUnselect))
	mux.HandleFunc("POST /programs/rename", s.withAuthPost(s.handleProgramsRename))

	mux.HandleFunc("POST /library/add", s.withAuthPost(s.handleLibraryAdd))

	mux.HandleFunc("POST /settings/profile", s.withAuthPost(s.handleSettingsProfile))
	mux.HandleFunc("POST /settings/update", s.withAuthPost(s.handleSettingsUpdate))
	mux.HandleFunc("POST /settings/reset", s.withAuthPost(s.handleSettingsReset))
	mux.HandleFunc("POST /settings/delete", s.withAuthPost(s.handleSettingsDelete))

	mux.HandleFunc("POST /program/rename", s.withAuthPost(s.handleProgramRename))
	mux.HandleFunc("POST /program/import", s.withAuthPost(s.handleProgramImport))

	mux.HandleFunc("POST /settings/exercises/poses", s.withAuthPost(s.handleExercisesPoses))
	mux.HandleFunc("POST /settings/exercises/create", s.withAuthPost(s.handleExercisesCreate))
	mux.HandleFunc("POST /settings/exercises/import", s.withAuthPost(s.handleExercisesImport))

	mux.HandleFunc("POST /editor/mutate", s.withAuthPost(s.handleEditorMutate))
	mux.HandleFunc("POST /editor/save", s.withAuthPost(s.handleEditorSave))

	mux.HandleFunc("POST /coach/age", s.withAuthPost(s.handleCoachAge))
	mux.HandleFunc("POST /coach/consent", s.withAuthPost(s.handleCoachConsent))
	mux.HandleFunc("POST /coach/ask", s.withAuthPost(s.handleCoachAsk))
	mux.HandleFunc("POST /coach/undo", s.withAuthPost(s.handleCoachUndo))
	mux.HandleFunc("POST /coach/report", s.withAuthPost(s.handleCoachReport))
	mux.HandleFunc("POST /coach/parent", s.withAuthPost(s.handleCoachParent))

	// 404 fallback for unknown routes
	mux.HandleFunc("/", s.handleNotFound)

	csrf := http.NewCrossOriginProtection()
	return csrf.Handler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Add("Vary", "User-Agent")
		mux.ServeHTTP(w, r)
	}))
}

type authedHandler func(w http.ResponseWriter, r *http.Request, sess auth.Session)

func (s *server) withAuthGet(next authedHandler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		sess := s.sessionFor(r)
		if !sess.Authorized {
			s.renderAuth(w, r, sess, false, "")
			return
		}
		next(w, r, sess)
	}
}

func (s *server) withAuthPost(next authedHandler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		sess := s.sessionFor(r)
		if !sess.Authorized {
			redirect(w, r, "/login")
			return
		}
		next(w, r, sess)
	}
}

func (s *server) handleNotFound(w http.ResponseWriter, r *http.Request) {
	sess := s.sessionFor(r)
	body := h.Frag(
		h.H1(h.Text("Not Found")),
		h.P(h.Text(fmt.Sprintf("Page `%s` not found.", r.URL.Path))),
	)
	s.writeDocument(w, http.StatusNotFound, sess, "Not Found", body)
}

func (s *server) renderDoc(w http.ResponseWriter, sess auth.Session, title string, body h.Node) {
	s.writeDocument(w, http.StatusOK, sess, title, body)
}

func (s *server) writeDocument(w http.ResponseWriter, status int, sess auth.Session, title string, content h.Node) {
	if title == "" {
		title = defaultTitle
	}
	l := i18n.Lang(sess.Lang)
	if !i18n.Valid(sess.Lang) {
		l = i18n.EN
	}

	doc := h.Frag(
		h.Raw("<!doctype html>"),
		h.El("html", h.LangAttr("en"),
			h.El("head",
				h.Meta(h.Attr("charset", "utf-8")),
				h.Meta(h.Name("viewport"), h.Attr("content", "width=device-width, initial-scale=1, maximum-scale=1, viewport-fit=cover")),
				h.Meta(h.Name("theme-color"), h.Attr("content", "#0f172a")),
				h.Meta(h.Name("mobile-web-app-capable"), h.Attr("content", "yes")),
				h.Meta(h.Name("apple-mobile-web-app-capable"), h.Attr("content", "yes")),
				h.Meta(h.Name("apple-mobile-web-app-status-bar-style"), h.Attr("content", "black-translucent")),
				h.Meta(h.Name("apple-mobile-web-app-title"), h.Attr("content", "morning30.com")),

				h.Meta(h.Name("description"), h.Attr("content", "A free, voice-guided 30-day morning workout you can do anywhere with just a mat. Daily progression, streaks, male/female figures, and 28 languages. Open-source PWA.")),
				h.Meta(h.Name("application-name"), h.Attr("content", "morning30.com")),
				h.Meta(h.Name("robots"), h.Attr("content", "index, follow")),
				h.Link(h.Rel("canonical"), h.Href("https://morning30.com/")),
				h.Meta(h.Attr("property", "og:type"), h.Attr("content", "website")),
				h.Meta(h.Attr("property", "og:site_name"), h.Attr("content", "morning30.com")),
				h.Meta(h.Attr("property", "og:title"), h.Attr("content", "morning30.com — 30-day morning workout")),
				h.Meta(h.Attr("property", "og:description"), h.Attr("content", "A free, voice-guided 30-day morning workout you can do anywhere with just a mat. Daily progression, streaks, and 28 languages.")),
				h.Meta(h.Attr("property", "og:url"), h.Attr("content", "https://morning30.com/")),
				h.Meta(h.Attr("property", "og:image"), h.Attr("content", "https://morning30.com/static/icon-512.png")),
				h.Meta(h.Attr("property", "og:image:width"), h.Attr("content", "512")),
				h.Meta(h.Attr("property", "og:image:height"), h.Attr("content", "512")),
				h.Meta(h.Name("twitter:card"), h.Attr("content", "summary")),
				h.Meta(h.Name("twitter:title"), h.Attr("content", "morning30.com — 30-day morning workout")),
				h.Meta(h.Name("twitter:description"), h.Attr("content", "A free, voice-guided 30-day morning workout you can do anywhere with just a mat.")),
				h.Meta(h.Name("twitter:image"), h.Attr("content", "https://morning30.com/static/icon-512.png")),

				h.Link(h.Rel("manifest"), h.Href("/static/manifest.webmanifest")),
				h.Link(h.Rel("icon"), h.Type("image/svg+xml"), h.Href("/static/icon.svg")),
				h.Link(h.Rel("icon"), h.Type("image/png"), h.Attr("sizes", "192x192"), h.Href("/static/icon-192.png")),
				h.Link(h.Rel("apple-touch-icon"), h.Href("/static/icon-180.png")),
				h.Link(h.Rel("stylesheet"), h.Href(assets.StylePath())),
				h.Title(h.Text(title)),
				h.Script(h.Type("application/ld+json"), h.Raw(jsonLDApp)),
				h.Script(h.Raw(dataShimJS)),
				h.Script(h.Src(assets.UIPath()), h.Flag("defer", true)),
			),
			h.El("body",
				h.Div(
					h.Class("app-lang"),
					h.LangAttr(i18n.BCP47(l)),
					h.DirAttr(i18n.Dir(l)),
					h.InlineScript(assets.AppBridge),
					content,
				),
				h.Script(h.Raw(swBootJS)),
			),
		),
	)

	var sb strings.Builder
	sb.Grow(16384)
	doc.WriteTo(&sb)

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_, _ = io.WriteString(w, sb.String())
}
