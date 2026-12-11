package pages

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"morning30/internal/app"
	"morning30/internal/auth"
)

func TestDeviceGuestRestoresOnlyLiveGuests(t *testing.T) {
	database, registeredSess := settingsTestUser(t)
	guest, err := database.CreateGuest("guest:original", "ru")
	if err != nil {
		t.Fatal(err)
	}
	if err := database.SetLevel(guest.ID, 2); err != nil {
		t.Fatal(err)
	}
	if err := database.CreateSession("original", guest.ID, auth.SessionTTL); err != nil {
		t.Fatal(err)
	}
	if err := database.CreateSession("registered", registeredSess.UserID, auth.SessionTTL); err != nil {
		t.Fatal(err)
	}

	for _, token := range []string{"original", "registered", "expired", ""} {
		t.Run("cookie_"+token, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/auth/guest", nil)
			if token != "" {
				req.AddCookie(&http.Cookie{Name: auth.GuestReturnCookie, Value: token})
			}
			rec := httptest.NewRecorder()
			u, active, restored, err := deviceGuest(rec, req, "en")
			cleared := false
			for _, c := range rec.Result().Cookies() {
				if c.Name == auth.GuestReturnCookie && c.MaxAge < 0 && c.Path == "/" && c.Secure && c.HttpOnly {
					cleared = true
				}
			}
			if err != nil || !u.IsGuest || active == "" || cleared != (token != "") {
				t.Fatalf("invalid guest result for %q: restored=%v cleared=%v err=%v", token, restored, cleared, err)
			}
			sess := app.SessionFromUser(u)
			if token == "original" {
				if !restored || active != token || sess.UserID != guest.ID || sess.Level != 2 || sess.Lang != "ru" {
					t.Error("existing guest session, level or language were lost")
				}
			} else if restored || u.ID == guest.ID || u.ID == registeredSess.UserID || active == token {
				t.Error("an expired, registered or missing cookie must start a new guest session")
			}
			saved, ok, err := database.SessionUser(active)
			if err != nil || !ok || saved.ID != u.ID {
				t.Error("active session must belong to the selected guest")
			}
		})
	}
}
