package pages

import (
	"net/http"
	"testing"

	"github.com/doors-dev/doors"
	"morning30/internal/app"
	"morning30/internal/auth"
)

type guestCookieRequest struct {
	doors.RequestPointer
	back    string
	cleared bool
}

func (r *guestCookieRequest) GetCookie(name string) (*http.Cookie, error) {
	if name == auth.GuestReturnCookie && r.back != "" {
		return &http.Cookie{Name: name, Value: r.back}, nil
	}
	return nil, http.ErrNoCookie
}

func (r *guestCookieRequest) SetCookie(c *http.Cookie) {
	r.cleared = c.Name == auth.GuestReturnCookie && c.MaxAge < 0 && c.Path == "/" && c.Secure && c.HttpOnly
}

func TestDeviceGuestRestoresOnlyLiveGuests(t *testing.T) {
	database, settings, _ := settingsTestPage(t)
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
	if err := database.CreateSession("registered", settings.sess.UserID, auth.SessionTTL); err != nil {
		t.Fatal(err)
	}

	for _, token := range []string{"original", "registered", "expired", ""} {
		t.Run("cookie_"+token, func(t *testing.T) {
			request := &guestCookieRequest{back: token}
			u, active, restored, err := deviceGuest(request, "en")
			if err != nil || !u.IsGuest || active == "" || request.cleared != (token != "") {
				t.Fatalf("invalid guest result for %q: restored=%v cleared=%v err=%v", token, restored, request.cleared, err)
			}
			sess := app.SessionFromUser(u)
			if token == "original" {
				if !restored || active != token || sess.UserID != guest.ID || sess.Level != 2 || sess.Lang != "ru" {
					t.Error("existing guest session, level or language were lost")
				}
			} else if restored || u.ID == guest.ID || u.ID == settings.sess.UserID || active == token {
				t.Error("an expired, registered or missing cookie must start a new guest session")
			}
			saved, ok, err := database.SessionUser(active)
			if err != nil || !ok || saved.ID != u.ID {
				t.Error("active session must belong to the selected guest")
			}
		})
	}
}
