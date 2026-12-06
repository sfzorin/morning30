// Managed by GoX v0.1.36

//line auth.gox:1
package pages

import (
	"context"
	"net/http"
	"strings"

	"morning30/internal/app"
	"morning30/internal/auth"
	"morning30/internal/db"
	"morning30/internal/i18n"
	"morning30/internal/landing"
	"morning30/path"

	"github.com/doors-dev/doors"
	"github.com/doors-dev/gox"
)

// credentials is the decoded login/registration form.
type credentials struct {
	Name     string `form:"name"`
	Email    string `form:"email"`
	Password string `form:"password"`
}

// authPage renders the login or registration screen.
type authPage struct {
	sess     auth.Session
	auth     doors.Source[auth.Session]
	path     doors.Source[path.Path]
	register bool
	googleSignIn bool
 appleSignIn bool
}

//line auth.gox:36
func (a authPage) Main() gox.Elem {
	return gox.Elem(func(__c gox.Cursor) (__e error) {
		ctx := __c.Context(); _ = ctx
//line auth.gox:38
		l := i18n.Lang(a.sess.Lang)
		// Local error message state for this render.
		msg := doors.NewSource("")
		title := i18n.T(l, "auth.login")
		submitLabel := i18n.T(l, "auth.login_btn")
		switchText := i18n.T(l, "auth.no_account")
		switchLabel := i18n.T(l, "auth.register")
		switchTo := path.Path{Page: path.Register}
		backTo := path.Login
		if a.sess.Authorized {
			backTo = path.Home
		}
		showBack := a.register || a.sess.Authorized
		if a.register {
			title = i18n.T(l, "auth.register")
			submitLabel = i18n.T(l, "auth.register_btn")
			switchText = i18n.T(l, "auth.have_account")
			switchLabel = i18n.T(l, "auth.login")
			switchTo = path.Path{Page: path.Login}
		}

		__e = __c.Init("title"); if __e != nil { return }
		{
			__e = __c.Submit(); if __e != nil { return }
//line auth.gox:59
			__e = __c.Any(i18n.T(l, "app.name") + " — " + i18n.T(l, "app.tagline")); if __e != nil { return }
		}
		__e = __c.Close(); if __e != nil { return }
		__e = __c.Init("main"); if __e != nil { return }
		{
//line auth.gox:60
			__e = __c.Set("class", "auth"); if __e != nil { return }
			__e = __c.Submit(); if __e != nil { return }
//line auth.gox:61
			if showBack {
				__e = __c.Init("div"); if __e != nil { return }
				{
//line auth.gox:62
					__e = __c.Set("class", "lib-head auth-head"); if __e != nil { return }
					__e = __c.Submit(); if __e != nil { return }
//line auth.gox:63
					__e = (doors.ALink{Model: path.Path{Page: backTo}}).Proxy(__c, gox.Elem(func(__c gox.Cursor) (__e error) {
						ctx := __c.Context(); _ = ctx
						__e = __c.Init("a"); if __e != nil { return }
						{
//line auth.gox:63
							__e = __c.Set("class", "lib-back"); if __e != nil { return }
//line auth.gox:63
							__e = __c.Set("data-back-paths", "/ /login /register /settings"); if __e != nil { return }
//line auth.gox:63
							__e = __c.Set("aria-label", i18n.T(l, "workout.prev")); if __e != nil { return }
							__e = __c.Submit(); if __e != nil { return }
//line auth.gox:63
							__e = __c.Any(icon("back", false)); if __e != nil { return }
						}
						__e = __c.Close(); if __e != nil { return }
					return })); if __e != nil { return }
					__e = __c.Init("h1"); if __e != nil { return }
					{
						__e = __c.Submit(); if __e != nil { return }
//line auth.gox:64
						__e = __c.Any(title); if __e != nil { return }
					}
					__e = __c.Close(); if __e != nil { return }
				}
				__e = __c.Close(); if __e != nil { return }
			}
			__e = __c.Init("div"); if __e != nil { return }
			{
//line auth.gox:67
				__e = __c.Set("class", "auth-card"); if __e != nil { return }
				__e = __c.Submit(); if __e != nil { return }
				__e = __c.Init("div"); if __e != nil { return }
				{
//line auth.gox:68
					__e = __c.Set("class", "logo"); if __e != nil { return }
					__e = __c.Submit(); if __e != nil { return }
//line auth.gox:68
					__e = __c.Any(logoMark(64)); if __e != nil { return }
				}
				__e = __c.Close(); if __e != nil { return }
				__e = __c.Init("h1"); if __e != nil { return }
				{
//line auth.gox:69
					__e = __c.Set("class", "brand"); if __e != nil { return }
					__e = __c.Submit(); if __e != nil { return }
//line auth.gox:69
					__e = __c.Any(i18n.T(l, "app.name")); if __e != nil { return }
				}
				__e = __c.Close(); if __e != nil { return }
				__e = __c.Init("p"); if __e != nil { return }
				{
//line auth.gox:70
					__e = __c.Set("class", "tagline"); if __e != nil { return }
					__e = __c.Submit(); if __e != nil { return }
//line auth.gox:70
					__e = __c.Any(i18n.T(l, "app.tagline")); if __e != nil { return }
				}
				__e = __c.Close(); if __e != nil { return }
//line auth.gox:71
				if !showBack {
					__e = __c.Init("h2"); if __e != nil { return }
					{
						__e = __c.Submit(); if __e != nil { return }
//line auth.gox:71
						__e = __c.Any(title); if __e != nil { return }
					}
					__e = __c.Close(); if __e != nil { return }
				}
//line auth.gox:72
				if a.appleSignIn {
//line auth.gox:73
					__e = __c.Any(appleButton(l, a.sess.IsGuest)); if __e != nil { return }
				}
//line auth.gox:75
				if a.googleSignIn {
//line auth.gox:76
					__e = __c.Any(googleButton(l, false, a.sess.IsGuest)); if __e != nil { return }
				}
//line auth.gox:78
				__e = (doors.ASubmit[credentials]{On: a.submit(msg)}).Proxy(__c, gox.Elem(func(__c gox.Cursor) (__e error) {
					ctx := __c.Context(); _ = ctx
					__e = __c.Init("form"); if __e != nil { return }
					{
//line auth.gox:78
						__e = __c.Set("method", "post"); if __e != nil { return }
//line auth.gox:78
						__e = __c.Set("class", "form"); if __e != nil { return }
						__e = __c.Set("novalidate", true); if __e != nil { return }
						__e = __c.Submit(); if __e != nil { return }
//line auth.gox:79
						if a.register {
							__e = __c.Init("label"); if __e != nil { return }
							{
								__e = __c.Submit(); if __e != nil { return }
//line auth.gox:81
								__e = __c.Any(i18n.T(l, "auth.name")); if __e != nil { return }
								__e = __c.InitVoid("input"); if __e != nil { return }
								{
//line auth.gox:82
									__e = __c.Set("name", "name"); if __e != nil { return }
//line auth.gox:82
									__e = __c.Set("type", "text"); if __e != nil { return }
//line auth.gox:82
									__e = __c.Set("autocomplete", "given-name"); if __e != nil { return }
//line auth.gox:82
									__e = __c.Set("maxlength", "40"); if __e != nil { return }
								}
								__e = __c.Submit(); if __e != nil { return }
							}
							__e = __c.Close(); if __e != nil { return }
						}
						__e = __c.Init("label"); if __e != nil { return }
						{
							__e = __c.Submit(); if __e != nil { return }
//line auth.gox:86
							__e = __c.Any(i18n.T(l, "auth.email")); if __e != nil { return }
							__e = __c.InitVoid("input"); if __e != nil { return }
							{
//line auth.gox:87
								__e = __c.Set("name", "email"); if __e != nil { return }
//line auth.gox:87
								__e = __c.Set("type", "email"); if __e != nil { return }
//line auth.gox:87
								__e = __c.Set("autocomplete", "email"); if __e != nil { return }
//line auth.gox:87
								__e = __c.Set("inputmode", "email"); if __e != nil { return }
								__e = __c.Set("required", true); if __e != nil { return }
							}
							__e = __c.Submit(); if __e != nil { return }
						}
						__e = __c.Close(); if __e != nil { return }
						__e = __c.Init("label"); if __e != nil { return }
						{
							__e = __c.Submit(); if __e != nil { return }
//line auth.gox:90
							__e = __c.Any(i18n.T(l, "auth.password")); if __e != nil { return }
							__e = __c.InitVoid("input"); if __e != nil { return }
							{
//line auth.gox:91
								__e = __c.Set("name", "password"); if __e != nil { return }
//line auth.gox:91
								__e = __c.Set("type", "password"); if __e != nil { return }
//line auth.gox:91
								__e = __c.Set("autocomplete", "current-password"); if __e != nil { return }
								__e = __c.Set("required", true); if __e != nil { return }
							}
							__e = __c.Submit(); if __e != nil { return }
						}
						__e = __c.Close(); if __e != nil { return }
//line auth.gox:93
						__e = __c.Any(msg.Bind(func(m string) gox.Elem {
					return gox.Elem(func(__c gox.Cursor) (__e error) {
						ctx := __c.Context(); _ = ctx
//line auth.gox:94
						if m != "" {
							__e = __c.Init("p"); if __e != nil { return }
							{
//line auth.gox:95
								__e = __c.Set("class", "err"); if __e != nil { return }
								__e = __c.Submit(); if __e != nil { return }
//line auth.gox:95
								__e = __c.Any(m); if __e != nil { return }
							}
							__e = __c.Close(); if __e != nil { return }
						}
					return })
//line auth.gox:97
				})); if __e != nil { return }
						__e = __c.Init("button"); if __e != nil { return }
						{
//line auth.gox:98
							__e = __c.Set("class", "btn primary"); if __e != nil { return }
//line auth.gox:98
							__e = __c.Set("type", "submit"); if __e != nil { return }
							__e = __c.Submit(); if __e != nil { return }
//line auth.gox:98
							__e = __c.Any(submitLabel); if __e != nil { return }
						}
						__e = __c.Close(); if __e != nil { return }
					}
					__e = __c.Close(); if __e != nil { return }
				return })); if __e != nil { return }
				__e = __c.Init("p"); if __e != nil { return }
				{
//line auth.gox:100
					__e = __c.Set("class", "switch"); if __e != nil { return }
					__e = __c.Submit(); if __e != nil { return }
//line auth.gox:101
					__e = __c.Many(switchText, " "); if __e != nil { return }
//line auth.gox:102
					__e = (doors.ALink{Model: switchTo}).Proxy(__c, gox.Elem(func(__c gox.Cursor) (__e error) {
						ctx := __c.Context(); _ = ctx
						__e = __c.Init("a"); if __e != nil { return }
						{
							__e = __c.Submit(); if __e != nil { return }
//line auth.gox:102
							__e = __c.Any(switchLabel); if __e != nil { return }
						}
						__e = __c.Close(); if __e != nil { return }
					return })); if __e != nil { return }
				}
				__e = __c.Close(); if __e != nil { return }
//line auth.gox:104
				__e = (doors.AClick{On: a.guest}).Proxy(__c, gox.Elem(func(__c gox.Cursor) (__e error) {
					ctx := __c.Context(); _ = ctx
					__e = __c.Init("a"); if __e != nil { return }
					{
						__e = __c.Set("data-early-action", true); if __e != nil { return }
//line auth.gox:104
						__e = __c.Set("class", "guest-link"); if __e != nil { return }
//line auth.gox:104
						__e = __c.Set("role", "button"); if __e != nil { return }
						__e = __c.Submit(); if __e != nil { return }
//line auth.gox:104
						__e = __c.Any(i18n.T(l, "auth.continue_guest")); if __e != nil { return }
					}
					__e = __c.Close(); if __e != nil { return }
				return })); if __e != nil { return }
				__e = __c.Init("a"); if __e != nil { return }
				{
//line auth.gox:105
					__e = __c.Set("class", "courses-link"); if __e != nil { return }
//line auth.gox:105
					__e = __c.Set("href", landing.IndexPath(a.sess.Lang)); if __e != nil { return }
					__e = __c.Submit(); if __e != nil { return }
//line auth.gox:105
					__e = __c.Any(i18n.T(l, "home.courses")); if __e != nil { return }
				}
				__e = __c.Close(); if __e != nil { return }
				__e = __c.Init("a"); if __e != nil { return }
				{
//line auth.gox:106
					__e = __c.Set("class", "courses-link"); if __e != nil { return }
//line auth.gox:106
					__e = __c.Set("href", "/privacy?lang=" + string(l)); if __e != nil { return }
					__e = __c.Submit(); if __e != nil { return }
//line auth.gox:106
					__e = __c.Any(i18n.T(l, "app.privacy")); if __e != nil { return }
				}
				__e = __c.Close(); if __e != nil { return }
				__e = __c.Init("a"); if __e != nil { return }
				{
//line auth.gox:107
					__e = __c.Set("class", "courses-link"); if __e != nil { return }
//line auth.gox:107
					__e = __c.Set("href", "/support?lang=" + string(l)); if __e != nil { return }
					__e = __c.Submit(); if __e != nil { return }
//line auth.gox:107
					__e = __c.Any(i18n.T(l, "app.support")); if __e != nil { return }
				}
				__e = __c.Close(); if __e != nil { return }
//line auth.gox:108
				__e = __c.Any(langSwitch{sess: a.sess, auth: a.auth}); if __e != nil { return }
			}
			__e = __c.Close(); if __e != nil { return }
		}
		__e = __c.Close(); if __e != nil { return }
	return })
//line auth.gox:111
}

// Apple supplies the localized artwork. The link and its accessible name still
// work if the device cannot fetch the image.
//line auth.gox:115
func appleButton(l i18n.Lang, guest bool) gox.Elem {
	return gox.Elem(func(__c gox.Cursor) (__e error) {
		ctx := __c.Context(); _ = ctx
//line auth.gox:117
		label := i18n.T(l, "auth.apple")
		locale := strings.ReplaceAll(i18n.BCP47(l), "-", "_")
		switch l {
		case "ar": locale = "ar_SA"
		case "he": locale = "iw_IL"
		case "nb": locale = "no_NO"
		}
		img := "https://appleid.cdn-apple.com/appleid/button?color=black&width=220&height=44&scale=2&type=continue&locale=" + locale

		__e = __c.Init("div"); if __e != nil { return }
		{
//line auth.gox:126
			__e = __c.Set("class", "google-signin"); if __e != nil { return }
			__e = __c.Submit(); if __e != nil { return }
			__e = __c.Init("a"); if __e != nil { return }
			{
//line auth.gox:127
				__e = __c.Set("href", "/auth/apple/start"); if __e != nil { return }
//line auth.gox:127
				__e = __c.Set("target", "_top"); if __e != nil { return }
				__e = __c.Set("data-apple-signin", true); if __e != nil { return }
//line auth.gox:127
				__e = __c.Set("aria-label", label); if __e != nil { return }
//line auth.gox:127
				__e = __c.Set("style", "position:relative;display:inline-flex;align-items:center;justify-content:center;height:44px;width:220px;max-width:100%;background:black;color:white;border-radius:8px;text-decoration:none"); if __e != nil { return }
				__e = __c.Submit(); if __e != nil { return }
				__e = __c.Init("span"); if __e != nil { return }
				{
//line auth.gox:128
					__e = __c.Set("aria-hidden", "true"); if __e != nil { return }
					__e = __c.Submit(); if __e != nil { return }
//line auth.gox:128
					__e = __c.Any(label); if __e != nil { return }
				}
				__e = __c.Close(); if __e != nil { return }
//line auth.gox:129
				if l != "fa" {
					__e = __c.InitVoid("img"); if __e != nil { return }
					{
//line auth.gox:130
						__e = __c.Set("src", img); if __e != nil { return }
//line auth.gox:130
						__e = __c.Set("alt", ""); if __e != nil { return }
//line auth.gox:130
						__e = __c.Set("aria-hidden", "true"); if __e != nil { return }
//line auth.gox:130
						__e = __c.Set("width", "220"); if __e != nil { return }
//line auth.gox:130
						__e = __c.Set("height", "44"); if __e != nil { return }
//line auth.gox:130
						__e = __c.Set("referrerpolicy", "no-referrer"); if __e != nil { return }
//line auth.gox:130
						__e = __c.Set("style", "position:absolute;inset:0;width:100%;height:100%;object-fit:contain"); if __e != nil { return }
					}
					__e = __c.Submit(); if __e != nil { return }
				}
			}
			__e = __c.Close(); if __e != nil { return }
//line auth.gox:133
			if guest {
				__e = __c.Init("p"); if __e != nil { return }
				{
//line auth.gox:134
					__e = __c.Set("class", "google-notice"); if __e != nil { return }
					__e = __c.Submit(); if __e != nil { return }
//line auth.gox:134
					__e = __c.Any(i18n.Tf(l, "auth.apple_guest", i18n.T(l, "auth.continue_guest"))); if __e != nil { return }
				}
				__e = __c.Close(); if __e != nil { return }
			}
			__e = __c.Init("p"); if __e != nil { return }
			{
				__e = __c.Set("hidden", true); if __e != nil { return }
//line auth.gox:136
				__e = __c.Set("class", "err"); if __e != nil { return }
//line auth.gox:136
				__e = __c.Set("role", "alert"); if __e != nil { return }
				__e = __c.Set("data-apple-auth-error", true); if __e != nil { return }
				__e = __c.Submit(); if __e != nil { return }
//line auth.gox:136
				__e = __c.Any(i18n.T(l,"auth.apple_retry")); if __e != nil { return }
			}
			__e = __c.Close(); if __e != nil { return }
		}
		__e = __c.Close(); if __e != nil { return }
	return })
//line auth.gox:138
}

// A regular top-level link starts the HTTP sign-in flow outside the reactive router.
//line auth.gox:141
func googleButton(l i18n.Lang, link, guest bool) gox.Elem {
	return gox.Elem(func(__c gox.Cursor) (__e error) {
		ctx := __c.Context(); _ = ctx
//line auth.gox:143
		url, label := "/auth/google/start", "auth.google"
		if link {
			url, label = "/auth/google/start?link=1", "auth.google_link"
		}

		__e = __c.Init("div"); if __e != nil { return }
		{
//line auth.gox:148
			__e = __c.Set("class", "google-signin"); if __e != nil { return }
			__e = __c.Submit(); if __e != nil { return }
			__e = __c.Init("a"); if __e != nil { return }
			{
//line auth.gox:149
				__e = __c.Set("class", "google-btn"); if __e != nil { return }
//line auth.gox:149
				__e = __c.Set("href", url); if __e != nil { return }
//line auth.gox:149
				__e = __c.Set("target", "_top"); if __e != nil { return }
				__e = __c.Submit(); if __e != nil { return }
				__e = __c.InitVoid("img"); if __e != nil { return }
				{
//line auth.gox:150
					__e = __c.Set("src", "/static/google-signin.png"); if __e != nil { return }
//line auth.gox:150
					__e = __c.Set("width", "40"); if __e != nil { return }
//line auth.gox:150
					__e = __c.Set("height", "40"); if __e != nil { return }
//line auth.gox:150
					__e = __c.Set("alt", ""); if __e != nil { return }
				}
				__e = __c.Submit(); if __e != nil { return }
				__e = __c.Init("span"); if __e != nil { return }
				{
					__e = __c.Submit(); if __e != nil { return }
//line auth.gox:151
					__e = __c.Any(i18n.T(l, label)); if __e != nil { return }
				}
				__e = __c.Close(); if __e != nil { return }
			}
			__e = __c.Close(); if __e != nil { return }
//line auth.gox:153
			if guest {
				__e = __c.Init("p"); if __e != nil { return }
				{
//line auth.gox:154
					__e = __c.Set("class", "google-notice"); if __e != nil { return }
					__e = __c.Submit(); if __e != nil { return }
//line auth.gox:154
					__e = __c.Any(i18n.Tf(l, "auth.google_guest", i18n.T(l, "auth.continue_guest"))); if __e != nil { return }
				}
				__e = __c.Close(); if __e != nil { return }
			}
			__e = __c.Init("p"); if __e != nil { return }
			{
				__e = __c.Set("hidden", true); if __e != nil { return }
//line auth.gox:156
				__e = __c.Set("class", "err"); if __e != nil { return }
//line auth.gox:156
				__e = __c.Set("role", "alert"); if __e != nil { return }
				__e = __c.Set("data-google-auth-error", true); if __e != nil { return }
				__e = __c.Submit(); if __e != nil { return }
//line auth.gox:156
				__e = __c.Any(i18n.T(l, "auth.google_retry")); if __e != nil { return }
			}
			__e = __c.Close(); if __e != nil { return }
		}
		__e = __c.Close(); if __e != nil { return }
	return })
//line auth.gox:158
}

// guest resumes this device's guest workouts, or starts a fresh guest profile.
func (a authPage) guest(ctx context.Context, r doors.RequestPointer) bool {
	sess := a.sess
	if !sess.IsGuest {
		u, token, restored, err := deviceGuest(r, sess.Lang)
		if err != nil {
			return false
		}
		r.SetCookie(&http.Cookie{
			Name: "session", Value: token, Path: "/", HttpOnly: true, Secure: restored,
			SameSite: http.SameSiteLaxMode, MaxAge: int(auth.SessionTTL.Seconds()),
		})
		doors.SessionExpire(ctx, auth.SessionTTL)
		sess = app.SessionFromUser(u)
		a.auth.Update(ctx, sess)
	}
	next := path.Home
	if app.NeedsFitnessProfile(sess.UserID) {
		next = path.About
	}
	a.path.Update(ctx, path.Path{Page: next})
	return false
}

// A Google account with its own history leaves a return cookie for the old
// guest. The token can only restore a live guest, never a registered account.
func deviceGuest(r doors.RequestPointer, lang string) (db.User, string, bool, error) {
	if back, err := r.GetCookie(auth.GuestReturnCookie); err == nil {
		u, found, err := app.DB.SessionUser(back.Value)
		if err != nil {
			return db.User{}, "", false, err
		}
		r.SetCookie(&http.Cookie{
			Name: auth.GuestReturnCookie, Path: "/", Secure: true, HttpOnly: true,
			SameSite: http.SameSiteLaxMode, MaxAge: -1,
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

// submit returns the form handler bound to the given error-message source.
func (a authPage) submit(msg doors.Source[string]) func(context.Context, doors.RequestForm[credentials]) bool {
	return func(ctx context.Context, r doors.RequestForm[credentials]) bool {
		l := i18n.Lang(a.sess.Lang)
		data := r.Data()
		email := auth.NormalizeEmail(data.Email)
		pw := data.Password
		if email == "" || pw == "" {
			msg.Update(ctx, i18n.T(l, "auth.err_required"))
			return false
		}

		var u db.User
		if a.register {
			if !auth.ValidEmail(email) {
				msg.Update(ctx, i18n.T(l, "auth.err_bad_email"))
				return false
			}
			if len(pw) < 6 {
				msg.Update(ctx, i18n.T(l, "auth.err_short_pass"))
				return false
			}
			hash, err := auth.HashPassword(pw)
			if err != nil {
				msg.Update(ctx, i18n.T(l, "auth.err_required"))
				return false
			}
			name := strings.TrimSpace(data.Name)
			if len(name) > 40 {
				name = name[:40]
			}
			if a.sess.IsGuest && a.sess.UserID != 0 {
				// Upgrade the current guest in place, preserving progress.
				if err := app.DB.ConvertGuest(a.sess.UserID, email, hash, name); err != nil {
					msg.Update(ctx, i18n.T(l, "auth.err_exists"))
					return false
				}
				loaded, _, _ := app.DB.UserByEmail(email)
				u = loaded
			} else {
				created, err := app.DB.CreateUser(email, hash, a.sess.Lang, name)
				if err != nil {
					msg.Update(ctx, i18n.T(l, "auth.err_exists"))
					return false
				}
				u = created
			}
		} else {
			hash, ok, _ := app.DB.PassHash(email)
			if !ok || !auth.CheckPassword(hash, pw) {
				msg.Update(ctx, i18n.T(l, "auth.err_invalid"))
				return false
			}
			loaded, _, _ := app.DB.UserByEmail(email)
			u = loaded
		}

		// Establish a session: DB row + cookie + reactive session state.
		token, err := auth.NewToken()
		if err != nil {
			msg.Update(ctx, i18n.T(l, "auth.err_invalid"))
			return false
		}
		if err := app.DB.CreateSession(token, u.ID, auth.SessionTTL); err != nil {
			msg.Update(ctx, i18n.T(l, "auth.err_invalid"))
			return false
		}
		r.SetCookie(&http.Cookie{
			Name:     "session",
			Value:    token,
			Path:     "/",
			HttpOnly: true,
			SameSite: http.SameSiteLaxMode,
			MaxAge:   int(auth.SessionTTL.Seconds()),
		})
		doors.SessionExpire(ctx, auth.SessionTTL)
		a.auth.Update(ctx, app.SessionFromUser(u))
		next := path.Path{Page: path.Home}
		if !a.register && a.path.Get().Page == path.Settings {
			next = path.Path{Page: path.Settings}
		} else if app.NeedsFitnessProfile(u.ID) {
			next = path.Path{Page: path.About} // a newcomer first tells about themselves
		}
		a.path.Update(ctx, next)
		return false
	}
}
