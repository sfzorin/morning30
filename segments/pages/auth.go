package pages

import (
	"net/http"
	"strings"

	"morning30/internal/app"
	"morning30/internal/auth"
	"morning30/internal/db"
	h "morning30/internal/htmlx"
	"morning30/internal/i18n"
	"morning30/internal/landing"
)

func (s *server) handleLoginGet(w http.ResponseWriter, r *http.Request) {
	sess := s.sessionFor(r)
	s.renderAuth(w, r, sess, false, "")
}

func (s *server) handleRegisterGet(w http.ResponseWriter, r *http.Request) {
	sess := s.sessionFor(r)
	s.renderAuth(w, r, sess, true, "")
}

func (s *server) renderAuth(w http.ResponseWriter, r *http.Request, sess auth.Session, register bool, errMsg string) {
	l := i18n.Lang(sess.Lang)
	title := i18n.T(l, "auth.login")
	submitLabel := i18n.T(l, "auth.login_btn")
	switchText := i18n.T(l, "auth.no_account")
	switchLabel := i18n.T(l, "auth.register")
	switchHref := "/register"
	actionHref := "/login"
	backHref := "/login"
	if sess.Authorized {
		backHref = "/"
	}
	showBack := register || sess.Authorized
	if register {
		title = i18n.T(l, "auth.register")
		submitLabel = i18n.T(l, "auth.register_btn")
		switchText = i18n.T(l, "auth.have_account")
		switchLabel = i18n.T(l, "auth.login")
		switchHref = "/login"
		actionHref = "/register"
	}

	nextDest := "/"
	if r.URL.Path == "/settings" {
		nextDest = "/settings"
	}

	docTitle := i18n.T(l, "app.name") + " — " + i18n.T(l, "app.tagline")
	body := h.Main(
		h.Class("auth"),
		h.If(showBack, h.Div(
			h.Class("lib-head auth-head"),
			h.A(
				h.Class("lib-back"),
				h.Href(backHref),
				h.Data("swap", "push"),
				h.Data("back-paths", "/ /login /register /settings"),
				h.AriaLabel(i18n.T(l, "workout.prev")),
				icon("back", false),
			),
			h.H1(h.Text(title)),
		)),
		h.Div(
			h.Class("auth-card"),
			h.Div(h.Class("logo"), logoMark(64)),
			h.H1(h.Class("brand"), h.Text(i18n.T(l, "app.name"))),
			h.P(h.Class("tagline"), h.Text(i18n.T(l, "app.tagline"))),
			h.If(!showBack, h.H2(h.Text(title))),
			h.If(s.appleEnabled(r), appleButton(l, sess.IsGuest)),
			h.If(s.googleEnabled(r), googleButton(l, false, sess.IsGuest)),
			h.Form(
				h.Method("post"),
				h.Action(actionHref),
				h.Class("form"),
				h.Data("swap", "push"),
				h.Novalidate(true),
				h.Input(h.Type("hidden"), h.Name("next"), h.Value(nextDest)),
				h.If(register, h.Label(
					h.Text(i18n.T(l, "auth.name")),
					h.Input(h.Name("name"), h.Type("text"), h.Attr("autocomplete", "given-name"), h.Attr("maxlength", "40")),
				)),
				h.Label(
					h.Text(i18n.T(l, "auth.email")),
					h.Input(h.Name("email"), h.Type("email"), h.Attr("autocomplete", "email"), h.Attr("inputmode", "email"), h.Required(true)),
				),
				h.Label(
					h.Text(i18n.T(l, "auth.password")),
					h.Input(h.Name("password"), h.Type("password"), h.Attr("autocomplete", "current-password"), h.Required(true)),
				),
				h.If(errMsg != "", h.P(h.Class("err"), h.Text(errMsg))),
				h.Button(h.Class("btn primary"), h.Type("submit"), h.Text(submitLabel)),
			),
			h.P(
				h.Class("switch"),
				h.Text(switchText+" "),
				h.A(h.Href(switchHref), h.Data("swap", "push"), h.Text(switchLabel)),
			),
			h.Form(
				h.Method("post"),
				h.Action("/auth/guest"),
				h.Data("swap", "push"),
				h.Input(h.Type("hidden"), h.Name("next"), h.Value(nextDest)),
				h.Button(
					h.Class("guest-link"),
					h.Type("submit"),
					h.Style("background:none;border:0;padding:0;font:inherit;cursor:pointer"),
					h.Text(i18n.T(l, "auth.continue_guest")),
				),
			),
			h.A(h.Class("courses-link"), h.Href(landing.IndexPath(sess.Lang)), h.Text(i18n.T(l, "home.courses"))),
			h.A(h.Class("courses-link"), h.Href("/privacy?lang="+string(l)), h.Text(i18n.T(l, "app.privacy"))),
			h.A(h.Class("courses-link"), h.Href("/support?lang="+string(l)), h.Text(i18n.T(l, "app.support"))),
			langSwitchView(sess, r.URL.RequestURI(), false),
		),
	)
	s.renderDoc(w, sess, docTitle, body)
}

func appleButton(l i18n.Lang, guest bool) h.Node {
	label := i18n.T(l, "auth.apple")
	locale := strings.ReplaceAll(i18n.BCP47(l), "-", "_")
	switch l {
	case "ar":
		locale = "ar_SA"
	case "he":
		locale = "iw_IL"
	case "nb":
		locale = "no_NO"
	}
	img := "https://appleid.cdn-apple.com/appleid/button?color=black&width=220&height=44&scale=2&type=continue&locale=" + locale
	return h.Div(
		h.Class("google-signin"),
		h.A(
			h.Href("/auth/apple/start"),
			h.Target("_top"),
			h.DataFlag("apple-signin", true),
			h.AriaLabel(label),
			h.Style("position:relative;display:inline-flex;align-items:center;justify-content:center;height:44px;width:220px;max-width:100%;background:black;color:white;border-radius:8px;text-decoration:none"),
			h.Span(h.AriaHidden("true"), h.Text(label)),
			h.If(l != "fa", h.Img(
				h.Src(img),
				h.Attr("alt", ""),
				h.AriaHidden("true"),
				h.Attr("width", "220"),
				h.Attr("height", "44"),
				h.Attr("referrerpolicy", "no-referrer"),
				h.Style("position:absolute;inset:0;width:100%;height:100%;object-fit:contain"),
			)),
		),
		h.If(guest, h.P(h.Class("google-notice"), h.Text(i18n.Tf(l, "auth.apple_guest", i18n.T(l, "auth.continue_guest"))))) ,
		h.P(h.Hidden(true), h.Class("err"), h.Role("alert"), h.DataFlag("apple-auth-error", true), h.Text(i18n.T(l, "auth.apple_retry"))),
	)
}

func googleButton(l i18n.Lang, link, guest bool) h.Node {
	href, label := "/auth/google/start", "auth.google"
	if link {
		href, label = "/auth/google/start?link=1", "auth.google_link"
	}
	return h.Div(
		h.Class("google-signin"),
		h.A(
			h.Class("google-btn"),
			h.Href(href),
			h.Target("_top"),
			h.Img(h.Src("/static/google-signin.png"), h.Attr("width", "40"), h.Attr("height", "40"), h.Attr("alt", "")),
			h.Span(h.Text(i18n.T(l, label))),
		),
		h.If(guest, h.P(h.Class("google-notice"), h.Text(i18n.Tf(l, "auth.google_guest", i18n.T(l, "auth.continue_guest"))))),
		h.P(h.Hidden(true), h.Class("err"), h.Role("alert"), h.DataFlag("google-auth-error", true), h.Text(i18n.T(l, "auth.google_retry"))),
	)
}

func (s *server) handleLoginPost(w http.ResponseWriter, r *http.Request) {
	s.handleCredentialsPost(w, r, false)
}

func (s *server) handleRegisterPost(w http.ResponseWriter, r *http.Request) {
	s.handleCredentialsPost(w, r, true)
}

func (s *server) handleCredentialsPost(w http.ResponseWriter, r *http.Request, register bool) {
	sess := s.sessionFor(r)
	_ = r.ParseForm()
	l := i18n.Lang(sess.Lang)
	email := auth.NormalizeEmail(r.FormValue("email"))
	pw := r.FormValue("password")
	nextDest := r.FormValue("next")
	if nextDest != "/settings" {
		nextDest = "/"
	}

	if email == "" || pw == "" {
		s.renderAuth(w, r, sess, register, i18n.T(l, "auth.err_required"))
		return
	}

	d := s.database()
	var u db.User
	if register {
		if !auth.ValidEmail(email) {
			s.renderAuth(w, r, sess, true, i18n.T(l, "auth.err_bad_email"))
			return
		}
		if len(pw) < 6 {
			s.renderAuth(w, r, sess, true, i18n.T(l, "auth.err_short_pass"))
			return
		}
		hash, err := auth.HashPassword(pw)
		if err != nil {
			s.renderAuth(w, r, sess, true, i18n.T(l, "auth.err_required"))
			return
		}
		name := strings.TrimSpace(r.FormValue("name"))
		if len(name) > 40 {
			name = name[:40]
		}
		if sess.IsGuest && sess.UserID != 0 {
			if err := d.ConvertGuest(sess.UserID, email, hash, name); err != nil {
				s.renderAuth(w, r, sess, true, i18n.T(l, "auth.err_exists"))
				return
			}
			u, _, _ = d.UserByEmail(email)
		} else {
			created, err := d.CreateUser(email, hash, sess.Lang, name)
			if err != nil {
				s.renderAuth(w, r, sess, true, i18n.T(l, "auth.err_exists"))
				return
			}
			u = created
		}
	} else {
		hash, ok, _ := d.PassHash(email)
		if !ok || !auth.CheckPassword(hash, pw) {
			s.renderAuth(w, r, sess, false, i18n.T(l, "auth.err_invalid"))
			return
		}
		u, _, _ = d.UserByEmail(email)
	}

	token, err := auth.NewToken()
	if err != nil || d.CreateSession(token, u.ID, auth.SessionTTL) != nil {
		s.renderAuth(w, r, sess, register, i18n.T(l, "auth.err_invalid"))
		return
	}
	http.SetCookie(w, &http.Cookie{
		Name:     "session",
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   int(auth.SessionTTL.Seconds()),
	})
	redirect(w, r, nextDest)
}

func (s *server) handleGuestPost(w http.ResponseWriter, r *http.Request) {
	sess := s.sessionFor(r)
	_ = r.ParseForm()
	nextDest := r.FormValue("next")
	if nextDest != "/settings" {
		nextDest = "/"
	}
	if !sess.IsGuest {
		_, token, restored, err := deviceGuest(w, r, sess.Lang)
		if err != nil {
			redirect(w, r, "/login")
			return
		}
		http.SetCookie(w, &http.Cookie{
			Name:     "session",
			Value:    token,
			Path:     "/",
			HttpOnly: true,
			Secure:   restored,
			SameSite: http.SameSiteLaxMode,
			MaxAge:   int(auth.SessionTTL.Seconds()),
		})
	}
	redirect(w, r, nextDest)
}

// deviceGuest restores this device's previous guest session from the return
// cookie when it still belongs to a live guest, or creates a fresh guest profile.
func deviceGuest(w http.ResponseWriter, r *http.Request, lang string) (db.User, string, bool, error) {
	if back, err := r.Cookie(auth.GuestReturnCookie); err == nil && back.Value != "" {
		u, found, err := app.DB.SessionUser(back.Value)
		if err != nil {
			return db.User{}, "", false, err
		}
		http.SetCookie(w, &http.Cookie{
			Name:     auth.GuestReturnCookie,
			Path:     "/",
			Secure:   true,
			HttpOnly: true,
			SameSite: http.SameSiteLaxMode,
			MaxAge:   -1,
		})
		if found && u.IsGuest {
			return u, back.Value, true, nil
		}
	}
	token, err := auth.NewToken()
	if err != nil {
		return db.User{}, "", false, err
	}
	suffix, err := auth.NewToken()
	if err != nil {
		return db.User{}, "", false, err
	}
	u, err := app.DB.CreateGuest("guest:"+suffix, lang)
	if err != nil {
		return db.User{}, "", false, err
	}
	err = app.DB.CreateSession(token, u.ID, auth.SessionTTL)
	return u, token, false, err
}

func (s *server) handleLangPost(w http.ResponseWriter, r *http.Request) {
	sess := s.sessionFor(r)
	_ = r.ParseForm()
	code := r.FormValue("lang")
	nextDest := r.FormValue("next")
	if i18n.Valid(code) {
		setLangCookie(w, code)
		if sess.Authorized && sess.UserID != 0 {
			_ = s.database().SetLang(sess.UserID, code)
		}
	}
	redirect(w, r, nextDest)
}

func (s *server) handleLogoutPost(w http.ResponseWriter, r *http.Request) {
	if c, err := r.Cookie("session"); err == nil && c.Value != "" {
		_ = s.database().DeleteSession(c.Value)
	}
	http.SetCookie(w, &http.Cookie{
		Name:     "session",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	})
	redirect(w, r, "/login")
}
