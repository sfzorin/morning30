package db

import (
	"errors"
	"path/filepath"
	"testing"
	"time"
)

func TestGoogleGuestProgressAndReturningUser(t *testing.T) {
	d := openTest(t)
	ctx := t.Context()
	guest, err := d.CreateGuest("guest:first", "ru")
	if err != nil {
		t.Fatal(err)
	}
	if err := d.CreateSession("old-guest-token", guest.ID, time.Hour); err != nil {
		t.Fatal(err)
	}
	if err := d.UpdateSettings(guest.ID, "Саша", "ru", 15, 25, 10, "min"); err != nil {
		t.Fatal(err)
	}
	if err := d.CompleteCycleDay(guest.ID, 7, 30); err != nil {
		t.Fatal(err)
	}
	if err := d.RecordActivity(guest.ID, "2026-01-12"); err != nil {
		t.Fatal(err)
	}

	id := GoogleIdentity{Subject: "1234", Email: " FIRST@example.com ", Name: "Google name"}
	first, err := d.SignInGoogle(ctx, id, guest.ID, "en")
	if err != nil || first.ID != guest.ID || first.IsGuest || first.Email != "first@example.com" ||
		first.Name != "Саша" || first.Lang != "ru" || first.Rest != 25 {
		t.Fatalf("upgraded user = %+v, err = %v", first, err)
	}
	if _, ok, err := d.SessionUser("old-guest-token"); ok || err != nil {
		t.Fatalf("old guest cookie accepted = %v, err = %v", ok, err)
	}
	if err := d.ConvertGuest(guest.ID, "wrong@example.com", "stale", "Wrong"); !errors.Is(err, ErrAccountNotFound) {
		t.Fatalf("stale password registration returned %v", err)
	}
	if err := d.CreateSession("new-account-token", first.ID, time.Hour); err != nil {
		t.Fatal(err)
	}

	other, err := d.CreateGuest("guest:other", "en")
	if err != nil {
		t.Fatal(err)
	}
	if err := d.CompleteCycleDay(other.ID, 3, 30); err != nil {
		t.Fatal(err)
	}
	if err := d.CreateSession("other-guest-token", other.ID, time.Hour); err != nil {
		t.Fatal(err)
	}
	// A new email or name at Google never changes ownership of a known subject.
	id.Email, id.Name = "updated@example.com", "Updated"
	for _, viewer := range []int64{0, other.ID, first.ID} {
		got, err := d.SignInGoogle(ctx, id, viewer, "de")
		if err != nil || got != first {
			t.Fatalf("returning viewer %d got %+v, %v, want %+v", viewer, got, err, first)
		}
	}
	if got, ok, err := d.SessionUser("other-guest-token"); err != nil || !ok || got != other {
		t.Fatalf("independent guest session = %+v, %v, %v", got, ok, err)
	}
	if got, ok, err := d.SessionUser("new-account-token"); err != nil || !ok || got != first {
		t.Fatalf("regular session = %+v, %v, %v", got, ok, err)
	}
	for userID, want := range map[int64]int{first.ID: 7, other.ID: 3} {
		if pos, err := d.Position(userID); err != nil || pos != want {
			t.Fatalf("user %d position = %d, %v, want %d", userID, pos, err, want)
		}
	}
	if streak, err := d.Streak(first.ID, "2026-01-12"); err != nil || streak != 1 {
		t.Fatalf("original workout history = %d, %v", streak, err)
	}
}

func TestGoogleEmailCollisionRequiresExplicitLink(t *testing.T) {
	d := openTest(t)
	ctx := t.Context()
	passwordUser, err := d.CreateUser("registered@example.com", "password hash", "en", "Owner")
	if err != nil {
		t.Fatal(err)
	}
	guest, err := d.CreateGuest("guest:new", "en")
	if err != nil {
		t.Fatal(err)
	}
	if err := d.CreateSession("guest-token", guest.ID, time.Hour); err != nil {
		t.Fatal(err)
	}
	id := GoogleIdentity{Subject: "5678", Email: "registered@example.com"}
	for _, viewer := range []int64{0, guest.ID, passwordUser.ID} {
		if _, err := d.SignInGoogle(ctx, id, viewer, "en"); !errors.Is(err, ErrEmailTaken) {
			t.Fatalf("email collision viewer %d returned %v", viewer, err)
		}
	}
	for _, viewer := range []int64{0, guest.ID} {
		if _, err := d.LinkGoogle(ctx, id, viewer); !errors.Is(err, ErrGoogleAccountConflict) {
			t.Fatalf("link without owner viewer %d returned %v", viewer, err)
		}
	}
	if got, ok, err := d.SessionUser("guest-token"); !ok || got != guest || err != nil {
		t.Fatalf("guest after rejected link = %+v, %v, %v", got, ok, err)
	}
	mismatch := GoogleIdentity{Subject: "5678", Email: "different@example.com"}
	if _, err := d.LinkGoogle(ctx, mismatch, passwordUser.ID); !errors.Is(err, ErrGoogleAccountConflict) {
		t.Fatalf("mismatched link returned %v", err)
	}
	if linked, err := d.HasGoogleIdentity(ctx, passwordUser.ID); linked || err != nil {
		t.Fatalf("premature link = %v, %v", linked, err)
	}
	for i := 0; i < 2; i++ {
		linked, err := d.LinkGoogle(ctx, id, passwordUser.ID)
		if err != nil || linked != passwordUser {
			t.Fatalf("explicit link = %+v, %v", linked, err)
		}
	}
	if linked, err := d.HasGoogleIdentity(ctx, passwordUser.ID); !linked || err != nil {
		t.Fatalf("persisted link = %v, %v", linked, err)
	}
	if hash, ok, err := d.PassHash(passwordUser.Email); err != nil || !ok || hash != "password hash" {
		t.Fatalf("password account changed after linking")
	}
	if got, err := d.SignInGoogle(ctx, id, 0, "en"); err != nil || got != passwordUser {
		t.Fatalf("signed in after linking = %+v, %v", got, err)
	}
	anotherSubject := GoogleIdentity{Subject: "8765", Email: id.Email}
	if _, err := d.LinkGoogle(ctx, anotherSubject, passwordUser.ID); !errors.Is(err, ErrGoogleAccountConflict) {
		t.Fatalf("link replacement returned %v", err)
	}
	other, err := d.CreateUser("different@example.com", "another hash", "de", "Other owner")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := d.SignInGoogle(ctx, id, other.ID, "en"); !errors.Is(err, ErrGoogleAccountConflict) {
		t.Fatalf("implicit account switch returned %v", err)
	}
	if _, err := d.LinkGoogle(ctx, mismatch, other.ID); !errors.Is(err, ErrGoogleAccountConflict) {
		t.Fatalf("attempt to move existing subject returned %v", err)
	}
	if err := d.DeleteUser(passwordUser.ID); err != nil {
		t.Fatal(err)
	}
	recreated, err := d.SignInGoogle(ctx, id, 0, "en")
	if err != nil || recreated.ID == passwordUser.ID || recreated.IsGuest || recreated.Email != id.Email {
		t.Fatalf("new sign-in after deletion = %+v, %v", recreated, err)
	}
}

func TestGoogleGuestUpgradeRollsBackWhenIdentityCannotBeStored(t *testing.T) {
	d := openTest(t)
	guest, err := d.CreateGuest("guest:rollback", "ru")
	if err != nil {
		t.Fatal(err)
	}
	if err := d.CreateSession("unchanged-guest-token", guest.ID, time.Hour); err != nil {
		t.Fatal(err)
	}
	if _, err := d.sql.Exec(`CREATE TRIGGER fail_google BEFORE INSERT ON google_identities
		BEGIN SELECT RAISE(ABORT, 'binding failed'); END`); err != nil {
		t.Fatal(err)
	}
	id := GoogleIdentity{Subject: "rollback", Email: "verified@example.com"}
	if _, err := d.SignInGoogle(t.Context(), id, guest.ID, "en"); err == nil {
		t.Fatal("failed binding unexpectedly succeeded")
	}
	if got, ok, err := d.SessionUser("unchanged-guest-token"); got != guest || !ok || err != nil {
		t.Fatalf("guest changed after rollback = %+v, %v, %v", got, ok, err)
	}
	if linked, err := d.HasGoogleIdentity(t.Context(), guest.ID); linked || err != nil {
		t.Fatalf("binding after rollback = %v, %v", linked, err)
	}
}

func TestGoogleConcurrentBindings(t *testing.T) {
	path := filepath.Join(t.TempDir(), "accounts.db")
	open := func() *DB {
		d, err := Open(path)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { d.Close() })
		return d
	}
	d1, d2 := open(), open()
	type result struct {
		user User
		err  error
	}
	ctx := t.Context()
	signInTogether := func(left, right GoogleIdentity, viewerID int64) (result, result) {
		start := make(chan struct{})
		results := make(chan result, 2)
		for i, d := range []*DB{d1, d2} {
			id := []GoogleIdentity{left, right}[i]
			go func() {
				<-start
				user, err := d.SignInGoogle(ctx, id, viewerID, "en")
				results <- result{user, err}
			}()
		}
		close(start)
		return <-results, <-results
	}
	id := GoogleIdentity{Subject: "1234", Email: "one@example.com", Name: "One"}
	a, b := signInTogether(id, id, 0)
	if a.err != nil || b.err != nil || a.user != b.user || a.user.Name != "One" {
		t.Fatalf("concurrent first sign-in = %+v, %+v", a, b)
	}
	if program, err := d1.ActiveProgram(a.user.ID); err != nil || program != "demo" {
		t.Fatalf("default program = %q, %v", program, err)
	}
	guest, err := d1.CreateGuest("guest:race", "en")
	if err != nil {
		t.Fatal(err)
	}
	left := GoogleIdentity{Subject: "L", Email: "left@example.com"}
	right := GoogleIdentity{Subject: "R", Email: "right@example.com"}
	a, b = signInTogether(left, right, guest.ID)
	if a.err != nil {
		a, b = b, a
	}
	if a.err != nil || a.user.ID != guest.ID || !errors.Is(b.err, ErrGoogleAccountConflict) {
		t.Fatalf("competing guest upgrades = %+v, %+v", a, b)
	}
}
